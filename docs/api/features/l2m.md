# l2m: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [track](#e7a04fc2888ae926) | arg0: android.net.Uri, arg1: int |  |
| [resolveShortlink](#4d6324d47d65511b) | arg0: com.linkedin.android.sharing.ShareBundleBuilder, arg1: java.lang.String, arg2: com.linkedin.android.infra.network.InternetConnectionMonitor, arg3: com.linkedin.android.l2m.shortlink.ShortlinkResolveFragment$2 |  |

<a id="e7a04fc2888ae926"></a>

## track

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/l2m/deeplink/CommTrackerImpl;->track(Landroid/net/Uri;I)V
```

Path/URL literals (presence does not prove endpoint use): `/`, `/comm/`, `/comm/tracking/`, `/tracking/`.

<a id="4d6324d47d65511b"></a>

## resolveShortlink

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/l2m/shortlink/ShortlinkResolver;->resolveShortlink(Lcom/linkedin/android/sharing/ShareBundleBuilder;Ljava/lang/String;Lcom/linkedin/android/infra/network/InternetConnectionMonitor;Lcom/linkedin/android/l2m/shortlink/ShortlinkResolveFragment$2;)V
```

Path/URL literals (presence does not prove endpoint use): `/slink`.
