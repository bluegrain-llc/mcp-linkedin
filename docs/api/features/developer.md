# developer: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [getToken](#77354832503f0ad4) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.developer.OAuthNetworkHelper$OAuthResponseListener |  |

<a id="77354832503f0ad4"></a>

## getToken

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/developer/OAuthNetworkHelper;->getToken(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/developer/OAuthNetworkHelper$OAuthResponseListener;)V
```

Path/URL literals (presence does not prove endpoint use): `/uas/oauth2/createToken`.
