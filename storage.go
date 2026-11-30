package linkedin

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
)

type Session struct {
	Schema         int               `json:"schema"`
	Authentication string            `json:"authentication"`
	Device         Device            `json:"device"`
	Cookies        map[string]string `json:"cookies"`
}

func (s Session) String() string { return "Session{credentials:redacted}" }
func (s Session) Fingerprint() string {
	hash := sha256.Sum256([]byte(s.Cookies["li_at"]))
	return hex.EncodeToString(hash[:])
}

var cookieName = regexp.MustCompile("^[A-Za-z0-9_!#$%&'*+.^`|~-]{1,128}$")

func (s Session) Validate() error {
	if err := s.Device.Validate(); err != nil {
		return err
	}
	for k, v := range s.Cookies {
		if !cookieName.MatchString(k) {
			return errors.New("invalid native cookie name")
		}
		for _, r := range v {
			if r < 32 || r >= 127 || r == ';' || r == '\\' {
				return errors.New("invalid native cookie value")
			}
		}
		if strings.Contains(v, "\"") && !(strings.HasPrefix(v, "\"") && strings.HasSuffix(v, "\"") && strings.Count(v, "\"") == 2) {
			return errors.New("invalid quoted native cookie")
		}
	}
	for _, k := range []string{"li_at", "JSESSIONID"} {
		if strings.Trim(s.Cookies[k], "\"") == "" {
			return errors.New("native session lacks required authentication cookies")
		}
	}
	return nil
}

type Store struct{ Root string }

func NewStore(root string) (*Store, error) {
	if root == "" {
		base := os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, e := os.UserHomeDir()
			if e != nil {
				return nil, errors.New("could not determine private configuration directory")
			}
			base = filepath.Join(home, ".config")
		}
		root = filepath.Join(base, "mcp-linkedin")
	}
	absolute, e := filepath.Abs(root)
	if e != nil {
		return nil, errors.New("invalid configuration directory")
	}
	return &Store{Root: absolute}, nil
}

var accountPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

func accountName(account string) error {
	if !accountPattern.MatchString(account) {
		return errors.New("account must contain 1–64 letters, digits, underscores or hyphens")
	}
	return nil
}
func privateDir(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return errors.New("could not create private storage directory")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("private storage directory must be a regular directory, not a symlink")
	}
	if err = os.Chmod(path, 0700); err != nil {
		return errors.New("could not secure private storage directory")
	}
	return nil
}
func (s *Store) dir(name string) (string, error) {
	if err := privateDir(s.Root); err != nil {
		return "", err
	}
	path := filepath.Join(s.Root, name)
	if err := privateDir(path); err != nil {
		return "", err
	}
	return path, nil
}
func (s *Store) path(dir, account string) (string, error) {
	if err := accountName(account); err != nil {
		return "", err
	}
	base, err := s.dir(dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, account+".json"), nil
}
func readPrivate(path string, max int64) ([]byte, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.ENOENT) {
			return nil, os.ErrNotExist
		}
		return nil, errors.New("could not open private regular file")
	}
	f := os.NewFile(uintptr(fd), "private")
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > max {
		return nil, errors.New("private file must be a regular file with mode 600 and bounded size")
	}
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(data)) > max {
		return nil, errors.New("could not read bounded private file")
	}
	return data, nil
}
func syncDir(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return errors.New("could not open journal directory for synchronization")
	}
	defer f.Close()
	if err = f.Sync(); err != nil {
		return errors.New("could not synchronize private directory")
	}
	return nil
}
func writePrivate(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return errors.New("could not encode private data")
	}
	if info, e := os.Lstat(path); e == nil && !info.Mode().IsRegular() {
		return errors.New("refusing to replace nonregular private file")
	} else if e != nil && !errors.Is(e, os.ErrNotExist) {
		return errors.New("could not inspect private destination")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-")
	if err != nil {
		return errors.New("could not create private file")
	}
	temp := f.Name()
	defer os.Remove(temp)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.New("could not synchronize private file")
	}
	if err = os.Rename(temp, path); err != nil {
		return errors.New("could not atomically save private file")
	}
	return syncDir(filepath.Dir(path))
}
func (s *Store) lock(name string) (func(), error) {
	dir, err := s.dir("locks")
	if err != nil {
		return nil, err
	}
	fd, err := syscall.Open(filepath.Join(dir, name+".lock"), syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, errors.New("could not acquire private storage lock")
	}
	f := os.NewFile(uintptr(fd), "lock")
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		f.Close()
		return nil, errors.New("invalid private storage lock")
	}
	if err = syscall.Flock(fd, syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, errors.New("could not acquire private storage lock")
	}
	return func() { syscall.Flock(fd, syscall.LOCK_UN); f.Close() }, nil
}
func (s *Store) Exists(account string) (bool, error) {
	p, e := s.path("accounts", account)
	if e != nil {
		return false, e
	}
	_, e = os.Lstat(p)
	if errors.Is(e, os.ErrNotExist) {
		return false, nil
	}
	return e == nil, e
}
func (s *Store) Load(account string) (Session, error) {
	p, err := s.path("accounts", account)
	if err != nil {
		return Session{}, err
	}
	data, err := readPrivate(p, 64_000)
	if errors.Is(err, os.ErrNotExist) {
		return Session{}, errors.New("account is not connected; stage a native login locally")
	}
	if err != nil {
		return Session{}, err
	}
	var session Session
	if json.Unmarshal(data, &session) != nil {
		return Session{}, errors.New("invalid private account record")
	}
	if session.Schema == 0 {
		if json.Unmarshal(data, &session.Cookies) != nil {
			return Session{}, errors.New("invalid legacy account record")
		}
		session.Device, err = s.AndroidDevice(account, nil)
		if err != nil {
			return Session{}, err
		}
		session.Schema = 1
		session.Authentication = "android"
	}
	if session.Schema != 1 || session.Authentication != "android" {
		return Session{}, errors.New("unsupported account record schema")
	}
	if session.Cookies == nil {
		return Session{}, errors.New("account record has no session cookies")
	}
	session.Cookies["JSESSIONID"] = strings.Trim(session.Cookies["JSESSIONID"], "\"")
	// Older native records predate extraction of Build.ID; preserve their device identity.
	if session.Device.SystemLocale == "" {
		session.Device.SystemLocale = session.Device.Locale
	}
	if err = session.Validate(); err != nil {
		return Session{}, err
	}
	return session, nil
}
func (s *Store) Save(account string, session Session, replace bool) error {
	if err := accountName(account); err != nil {
		return err
	}
	if err := session.Validate(); err != nil {
		return err
	}
	unlock, err := s.lock("account-" + account)
	if err != nil {
		return err
	}
	defer unlock()
	exists, err := s.Exists(account)
	if err != nil {
		return err
	}
	if exists && !replace {
		return errors.New("account already connected; explicit replacement is required")
	}
	p, err := s.path("accounts", account)
	if err != nil {
		return err
	}
	session.Schema = 1
	session.Authentication = "android"
	session.Cookies["JSESSIONID"] = strings.Trim(session.Cookies["JSESSIONID"], "\"")
	return writePrivate(p, session)
}
func (s *Store) Accounts() ([]string, error) {
	dir, e := s.dir("accounts")
	if e != nil {
		return nil, e
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return nil, errors.New("could not list private account aliases")
	}
	result := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), ".json") {
			name := strings.TrimSuffix(entry.Name(), ".json")
			if accountName(name) == nil {
				result = append(result, name)
			}
		}
	}
	sort.Strings(result)
	return result, nil
}
func (s *Store) Remove(account string) error {
	if err := accountName(account); err != nil {
		return err
	}
	unlock, err := s.lock("account-" + account)
	if err != nil {
		return err
	}
	defer unlock()
	for _, dir := range []string{"accounts", "pending-login", "devices"} {
		p, e := s.path(dir, account)
		if e != nil {
			return e
		}
		if e = os.Remove(p); e != nil && !errors.Is(e, os.ErrNotExist) {
			return errors.New("could not remove private account record")
		}
		if e = syncDir(filepath.Dir(p)); e != nil {
			return e
		}
	}
	return nil
}
func (s *Store) AndroidDevice(account string, provided *Device) (Device, error) {
	if err := accountName(account); err != nil {
		return Device{}, err
	}
	unlock, err := s.lock("device-" + account)
	if err != nil {
		return Device{}, err
	}
	defer unlock()
	p, err := s.path("devices", account)
	if err != nil {
		return Device{}, err
	}
	data, err := readPrivate(p, 16_384)
	if err == nil {
		var device Device
		if json.Unmarshal(data, &device) != nil {
			return Device{}, errors.New("invalid persisted Android profile")
		}
		if e := device.Validate(); e != nil {
			return Device{}, e
		}
		if provided != nil && provided.InstallationID != device.InstallationID {
			return Device{}, errors.New("account already has a persisted installation identity")
		}
		return device, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Device{}, err
	}
	var device Device
	if provided != nil {
		device = *provided
	} else {
		device, err = DefaultDevice()
		if err != nil {
			return Device{}, err
		}
	}
	if err = device.Validate(); err != nil {
		return Device{}, err
	}
	if err = writePrivate(p, device); err != nil {
		return Device{}, err
	}
	return device, nil
}
