# identity: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [getPlayUrl](#1ecacbd25602bace) | arg0: android.os.Bundle |  |
| [provideNotificationsShortcut](#d612d7bd0b8a7b52) | arg0: android.content.Context, arg1: com.linkedin.android.home.HomeIntent, arg2: com.linkedin.android.infra.network.I18NManager |  |

<a id="1ecacbd25602bace"></a>

## getPlayUrl

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/identity/profile/games/GamesWebViewBundleBuilder$Companion;->getPlayUrl(Landroid/os/Bundle;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `/`, `https://www.linkedin.com/games/view/`.

<a id="d612d7bd0b8a7b52"></a>

## provideNotificationsShortcut

DEX: `classes5.dex`. Return: `android.content.pm.ShortcutInfo`.

```text
Lcom/linkedin/android/identity/shared/IdentityApplicationModule;->provideNotificationsShortcut(Landroid/content/Context;Lcom/linkedin/android/home/HomeIntent;Lcom/linkedin/android/infra/network/I18NManager;)Landroid/content/pm/ShortcutInfo;
```
