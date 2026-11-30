# webrouter: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [add](#3e381b84a5ff32cd) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [configureUrlConnection](#79a1c95158a99a9f) | arg0: java.net.HttpURLConnection, arg1: com.linkedin.android.networking.request.AbstractRequest, arg2: java.util.LinkedHashMap |  |
| [createRequestHeaders](#2a1792a3feecc809) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [onErrorResponse](#62d06b9e4418fc57) | arg0: java.lang.Exception, arg1: java.lang.String, arg2: java.lang.Object |  |
| [getPackageNameToUse](#435fac974781b962) | arg0: android.app.Application |  |

<a id="3e381b84a5ff32cd"></a>

## add

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/webrouter/core/Request;->add(Lcom/linkedin/android/networking/request/AbstractRequest;)V
```


<a id="79a1c95158a99a9f"></a>

## configureUrlConnection

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/webrouter/core/Request;->configureUrlConnection(Ljava/net/HttpURLConnection;Lcom/linkedin/android/networking/request/AbstractRequest;Ljava/util/LinkedHashMap;)V
```


<a id="2a1792a3feecc809"></a>

## createRequestHeaders

DEX: `classes5.dex`. Return: `java.util.LinkedHashMap`.

```text
Lcom/linkedin/android/webrouter/core/Request;->createRequestHeaders(Lcom/linkedin/android/networking/request/AbstractRequest;)Ljava/util/LinkedHashMap;
```


<a id="62d06b9e4418fc57"></a>

## onErrorResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/webrouter/core/Request;->onErrorResponse(Ljava/lang/Exception;Ljava/lang/String;Ljava/lang/Object;)V
```

Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAYsKpcOPeootSaGMkBzYpm8zpQ.png`.

<a id="435fac974781b962"></a>

## getPackageNameToUse

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/webrouter/customtabs/impl/CustomTabPackageHelper;->getPackageNameToUse(Landroid/app/Application;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `http://www.example.com`.
