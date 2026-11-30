package linkedin

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"
)

type Device struct {
	Manufacturer   string  `json:"manufacturer"`
	Model          string  `json:"model"`
	Brand          string  `json:"brand"`
	AndroidVersion string  `json:"android_version"`
	SDK            int     `json:"sdk_int"`
	Locale         string  `json:"locale"`
	SystemLocale   string  `json:"system_locale,omitempty"`
	BuildID        string  `json:"build_id"`
	DensityDPI     int     `json:"density_dpi"`
	DisplayDensity float64 `json:"display_density"`
	DisplayWidth   int     `json:"display_width"`
	DisplayHeight  int     `json:"display_height"`
	Timezone       int     `json:"timezone"`
	TimezoneName   string  `json:"timezone_name"`
	InstallationID string  `json:"installation_id"`
	MPName         string  `json:"mp_name,omitempty"`
	MPVersion      string  `json:"mp_version,omitempty"`
}

func UUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", errors.New("secure randomness unavailable")
	}
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func DefaultDevice() (Device, error) {
	id, err := UUID()
	if err != nil {
		return Device{}, err
	}
	return Device{Manufacturer: "Xiaomi", Model: "24116RACCG", Brand: "Redmi", AndroidVersion: "16", SDK: 36, Locale: "en_US", SystemLocale: "en_US", BuildID: "BP2A.250605.031.A3", DensityDPI: 450, DisplayDensity: 2.8125, DisplayWidth: 1080, DisplayHeight: 2400, Timezone: -4, TimezoneName: "America/Santo_Domingo", InstallationID: id}, nil
}

var deviceField = regexp.MustCompile(`^[A-Za-z0-9_. -]{0,80}$`)
var localeField = regexp.MustCompile(`^[a-z]{2}_[A-Z]{2}$`)
var uuidField = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func (d Device) Validate() error {
	for _, value := range []string{d.Manufacturer, d.Model, d.Brand, d.AndroidVersion, d.BuildID, d.MPName, d.MPVersion} {
		if !deviceField.MatchString(value) {
			return errors.New("invalid Android device field")
		}
	}
	if d.Manufacturer == "" || d.AndroidVersion == "" || !localeField.MatchString(d.Locale) || (d.SystemLocale != "" && !localeField.MatchString(d.SystemLocale)) || !uuidField.MatchString(d.InstallationID) {
		return errors.New("invalid Android device identity or locale")
	}
	if d.SDK < 1 || d.SDK > 1000 || d.DensityDPI < 1 || d.DisplayWidth < 1 || d.DisplayHeight < 1 || d.DisplayDensity <= 0 || d.DisplayDensity > 10 || math.IsNaN(d.DisplayDensity) || math.IsInf(d.DisplayDensity, 0) || d.Timezone < -12 || d.Timezone > 14 || !regexp.MustCompile(`^[A-Za-z0-9_+/-]{1,80}$`).MatchString(d.TimezoneName) {
		return errors.New("invalid Android display or timezone")
	}
	return nil
}

func (d Device) UserAgent(auth bool) string {
	if auth {
		return "ANDROID OS"
	}
	locale := d.SystemLocale
	if locale == "" {
		locale = d.Locale
	}
	ua := fmt.Sprintf("%s/%d (Linux; U; Android %s; %s", protocol.App.Package, protocol.App.VersionCode, d.AndroidVersion, locale)
	if d.Model != "" {
		ua += "; " + d.Model
	}
	if d.BuildID != "" {
		ua += "; Build/" + d.BuildID
	}
	return ua + "; Cronet/" + protocol.App.CronetVersion + ")"
}

func (d Device) Headers(auth, graphql bool) http.Header {
	h := make(http.Header)
	h.Set("User-Agent", d.UserAgent(auth))
	h.Set("Accept-Language", strings.ReplaceAll(d.Locale, "_", "-"))
	h.Set("X-LI-Lang", d.Locale)
	h.Set("X-UDID", d.InstallationID)
	h.Set("X-RestLi-Protocol-Version", "2.0.0")
	dpi := map[int]string{120: "ldpi", 160: "mdpi", 213: "tvdpi", 240: "hdpi", 320: "xhdpi", 480: "xxhdpi", 640: "xxxhdpi"}[d.DensityDPI]
	if dpi == "" {
		dpi = "xhdpi"
	}
	tracking := map[string]any{"osName": "Android OS", "osVersion": fmt.Sprint(d.SDK), "clientVersion": protocol.App.Version, "clientMinorVersion": protocol.App.VersionCode, "model": d.Manufacturer + "_" + d.Model, "dpi": dpi, "displayDensity": d.DisplayDensity, "displayWidth": d.DisplayWidth, "displayHeight": d.DisplayHeight, "deviceType": "android", "appId": protocol.App.Package, "deviceId": d.InstallationID, "timezoneOffset": d.Timezone, "timezone": d.TimezoneName, "storeId": "us_googleplay", "isAdTrackingLimited": false}
	if d.MPName != "" {
		tracking["mpName"] = d.MPName
	}
	if d.MPVersion != "" {
		tracking["mpVersion"] = d.MPVersion
	}
	encoded, _ := json.Marshal(tracking)
	h.Set("X-LI-Track", string(encoded))
	if auth {
		h.Set("Accept", "application/json")
		h.Set("X-LI-User-Agent", fmt.Sprintf("LIAuthLibrary:0.0.3 %s:%s %s_%s:android_%s", protocol.App.Package, protocol.App.Version, d.Manufacturer, d.Model, d.AndroidVersion))
		return h
	}
	h.Set("x-restli-symbol-table-name", fmt.Sprintf("voyager-%d", protocol.Content.SymbolTableSize))
	if graphql {
		h.Set("Accept", protocol.Content.GraphQLAccept)
		h.Set("x-li-graphql-pegasus-client", "true")
	} else {
		h.Set("Accept", protocol.Content.APIAccept)
	}
	return h
}
