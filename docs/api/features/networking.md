# networking: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [code](#a4844ade91550329) |  |  |
| [contentLength](#ee9357e97817689e) |  |  |
| [getHeader](#8de71ff1367a0d46) | arg0: java.lang.String |  |
| [getRedirectUrl](#be8b33b33f506560) |  |  |
| [headers](#c865df6818200afa) |  |  |
| [requestHeaders](#11a0925497cbb470) |  |  |
| [onError](#6e5e1e29c243e9c0) | arg0: com.linkedin.android.networking.interfaces.RawResponse, arg1: com.linkedin.android.networking.NetworkRequestException |  |
| [onPreExecute](#84a281d0f9714cca) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [onResponse](#0ada8dc84f1ed946) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [run](#a672d00336662757) |  |  |
| [handleFailureResponse](#072a704cdba802d7) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: int, arg2: com.linkedin.android.networking.interfaces.RawResponse, arg3: com.linkedin.android.networking.NetworkRequestException |  |
| [handleSuccessResponse](#365389bd632eeac5) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: com.linkedin.android.networking.interfaces.RawResponse |  |
| [onRequestPreExecute](#4fc6c388c5437b07) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [performRequestAsync](#41fe4afcc9322b91) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [recordRequestEnd](#e384fdbae8cebf15) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: com.linkedin.android.networking.interfaces.RawResponse |  |
| [responseWithCachedBody](#45139b3910fcd376) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [triggerAntiAbuseListener](#755f8afc31de46c4) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [triggerPostLoginChallengeListener](#8a98ca571695103d) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [<init>](#e9559f9317a8aa29) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.InternationalizationApi, arg2: com.linkedin.android.networking.interfaces.NetworkEngine, arg3: com.linkedin.android.networking.cookies.LinkedInHttpCookieManager, arg4: com.linkedin.android.networking.AppConfig, arg5: com.linkedin.android.networking.interfaces.RequestFactory |  |
| [<init>](#402e6602fcae8c24) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.InternationalizationApi, arg2: java.util.concurrent.ExecutorService, arg3: com.linkedin.android.networking.interfaces.NetworkEngine, arg4: com.linkedin.android.networking.cookies.LinkedInHttpCookieManager, arg5: com.linkedin.android.networking.AppConfig, arg6: com.linkedin.android.antiabuse.AntiAbuseListenerImpl, arg7: com.linkedin.android.networking.postloginchallenge.PostLoginChallengeListener, arg8: boolean |  |
| [add](#8621947c117e2e9b) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [execute](#a413959ade01ec79) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [<init>](#40103ce9d5035603) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.NetworkEngine |  |
| [<clinit>](#d6663cab8ba85da9) |  |  |
| [<init>](#db45b0bdec3b4274) | arg0: com.linkedin.android.networking.cookies.PersistentCookieStore |  |
| [readCookieHeaders](#c2a5a1a5bdbc6051) | arg0: java.net.URI, arg1: boolean, arg2: boolean |  |
| [persistCookies](#5fec27f4f2696b4d) | arg0: java.net.URI, arg1: java.util.SortedSet |  |
| [removeAll](#c14084c1d2828788) |  |  |
| [save](#25ccba5468b94656) | arg0: com.linkedin.android.networking.cookies.LinkedInHttpCookieManager, arg1: java.net.URI, arg2: java.lang.String |  |
| [setDefaults](#39a839567c4f1603) |  |  |
| [addHTTP](#a6fff5a17d6499bd) | arg0: java.lang.String |  |
| [shouldOverrideUrlLoading](#681e4aabe32f82f7) | arg0: android.webkit.WebView, arg1: android.webkit.WebResourceRequest |  |
| [onCreateView](#b12de764302eed12) | arg0: android.view.LayoutInflater, arg1: android.view.ViewGroup, arg2: android.os.Bundle |  |
| [onCreateDialog](#92ab3daaf894438b) | arg0: android.os.Bundle |  |
| [logRequest](#365cbff82af04ee8) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: java.util.Map |  |
| [onRequest](#06b783892ffa6805) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [shouldDisrupt](#cade3fa645257b38) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [onResponse](#50e75dae8c088fa1) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [getDisruptionCallback](#0a493ccf55a99863) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [shouldDisrupt](#f67b0f9e197a3dec) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [onResponse](#58f0467c11d13161) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [shouldDisrupt](#ad683b28e3a9ec95) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [<init>](#89f4e18709e402e0) | arg0: com.linkedin.android.networking.request.RequestExecutionContext, arg1: com.linkedin.android.networking.engines.cronet.MessageLoopResponseInputStream |  |
| [getRawResponse](#a841c80c231a8a57) | arg0: org.chromium.net.UrlResponseInfo |  |
| [onCanceled](#0f7e96d8b114c706) | arg0: org.chromium.net.UrlRequest, arg1: org.chromium.net.UrlResponseInfo |  |
| [onFailed](#b040eb03b1792ce3) | arg0: org.chromium.net.UrlRequest, arg1: org.chromium.net.UrlResponseInfo, arg2: org.chromium.net.CronetException |  |
| [onRedirectReceived](#b3465e20fffcbf75) | arg0: org.chromium.net.UrlRequest, arg1: org.chromium.net.UrlResponseInfo, arg2: java.lang.String |  |
| [onResponseStarted](#5670628015eaf1aa) | arg0: org.chromium.net.UrlRequest, arg1: org.chromium.net.UrlResponseInfo |  |
| [onSucceeded](#b7188ee2ef3a991f) | arg0: org.chromium.net.UrlRequest, arg1: org.chromium.net.UrlResponseInfo |  |
| [recordNetworkRequestEnd](#10566c5329fd49d8) |  |  |
| [intercept](#61121c0e83444a73) | arg0: androidx.media3.common.util.GlProgram |  |
| [onRequestFinished](#b7df01b15c2ecfe7) | arg0: org.chromium.net.impl.zzet |  |
| [init](#bc764627a0f79d57) |  |  |
| [performBlockingRequest](#df59671221e60fa6) | arg0: int, arg1: com.linkedin.android.networking.request.RequestExecutionContext, arg2: boolean |  |
| [runCronetRequest](#389e166c5ce94687) | arg0: int, arg1: com.linkedin.android.networking.request.RequestExecutionContext, arg2: boolean |  |
| [seedBrowserIdCookie](#f87041c6ef170b13) | arg0: java.lang.String |  |
| [executeRequest](#5f497c3ad63f0e59) | arg0: com.linkedin.android.networking.request.RequestExecutionContext, arg1: boolean, arg2: org.chromium.net.ExperimentalCronetEngine, arg3: com.linkedin.android.networking.util.DirectByteBufferPoolProvider$DefaultDirectByteBufferPoolProvider |  |
| [close](#6679ea49999a484b) |  |  |
| [getLength](#8f11f9b40eebc0ab) |  |  |
| [read](#2b54f19068b32413) | arg0: org.chromium.net.UploadDataSink, arg1: java.nio.ByteBuffer |  |
| [rewind](#563f8f7724de508e) | arg0: org.chromium.net.UploadDataSink |  |
| [<clinit>](#8c0465f1b6126a52) |  |  |
| [<clinit>](#d798ff874e942422) |  |  |
| [start](#38f503c64566e95c) | arg0: io.grpc.ClientCall$Listener, arg1: io.grpc.Metadata |  |
| [interceptCall](#781e2dedb5aac226) | arg0: io.grpc.MethodDescriptor, arg1: io.grpc.CallOptions, arg2: io.grpc.Channel |  |
| [<clinit>](#5b44833af77fdd5b) |  |  |
| [<clinit>](#23b96ab712dc66d3) |  |  |
| [<init>](#0a18d2e8b355e702) |  |  |
| [nextInputStreamBuffer](#87d8602cbac88672) |  |  |
| [read](#4749bbf7d7312288) |  |  |
| [read](#9bda78c398c03bbf) | arg0: byte[], arg1: int, arg2: int |  |
| [getHeader](#e592abb3fa833859) | arg0: java.lang.String |  |
| [headers](#b608c0195144d93c) |  |  |
| [<clinit>](#ce8f1a35cbe7fe24) |  |  |
| [<init>](#d2484dc3eb095baf) | arg0: int |  |
| [onCompleted](#017526ff2010fd6a) |  |  |
| [onError](#91e5bce615d74ce9) | arg0: io.grpc.StatusRuntimeException |  |
| [onNext](#b4e91dc517bafeaf) | arg0: java.lang.Object |  |
| [<clinit>](#bdf95e199f7a557b) |  |  |
| [deliverFailure](#48756806edd7eb96) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: int, arg2: com.linkedin.android.networking.interfaces.RawResponse, arg3: com.linkedin.android.networking.NetworkRequestException |  |
| [deliverSuccess](#afe99b8651e64e44) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: com.linkedin.android.networking.interfaces.RawResponse |  |
| [dispatchUnary](#855382313c82bf3b) | arg0: com.linkedin.android.networking.grpc.GrpcMethodRoute, arg1: io.grpc.ClientCall, arg2: byte[], arg3: java.util.LinkedHashMap, arg4: com.linkedin.android.networking.grpc.GrpcHeaderHolder, arg5: io.grpc.Context$CancellableContext, arg6: androidx.navigation.NavDeepLinkBuilder |  |
| [execute$networking_grpc](#2142375545d4fbc9) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: java.util.LinkedHashMap |  |
| [handleResponse](#a80b42f95df08cfb) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: com.linkedin.android.networking.interfaces.RawResponse |  |
| [requestHeaders](#b221963d106ecefc) | arg0: com.linkedin.android.networking.request.AbstractRequest |  |
| [<init>](#75da30784a1894f8) | arg0: coil3.disk.DiskLruCache$Editor |  |
| [getAggregateBody](#48b5f0a1aac940e0) |  |  |
| [rewind](#acc64fe773a733e9) |  |  |
| [requestDidEnd](#86ca100a8aeeb165) | arg0: long, arg1: long, arg2: long, arg3: java.lang.String, arg4: java.lang.String |  |
| [<init>](#1f30f18cc4e3410d) | arg0: int, arg1: java.lang.String, arg2: com.linkedin.android.networking.interfaces.ResponseListener, arg3: com.linkedin.android.networking.interfaces.RequestDelegate, arg4: com.linkedin.android.networking.interfaces.PerfEventListener, arg5: com.linkedin.android.networking.interfaces.RequestBody |  |
| [cancel](#fe383c8b04ffe416) |  |  |
| [getBody](#2a51e69fd3976ee9) |  |  |
| [getHeaders](#b678259e3a2b6357) |  |  |
| [getMethod](#26dacb5ddd86871b) |  |  |
| [getUrl](#79cf9c9a034f8d30) |  |  |
| [create](#2330c25f3ab458c7) | arg0: java.lang.String, arg1: java.lang.String |  |
| [create](#7e5a104c8bea1f96) | arg0: java.lang.String, arg1: boolean, arg2: byte[] |  |
| [<init>](#939af2520e965a3b) |  |  |
| [create](#72de29dffe8b39b3) |  |  |
| [setParams](#d835c745f7df261b) | arg0: androidx.collection.ArrayMap |  |
| [parseBytes](#f3c648dfa21a5b7f) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseString](#726e0f3ce13a0f92) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [getContentLength](#ec932a4633cbf39d) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [getResponseHeaderSize](#d8e67a8b7b8900e9) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [getTreeId](#20705573711a4290) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [setDefaultHeaders](#9fd2789caea62e25) | arg0: java.util.Map, arg1: android.content.Context, arg2: com.linkedin.android.networking.AppConfig |  |
| [getTunnelRequest](#2751d4af21bd90bc) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: android.content.Context, arg2: int, arg3: com.linkedin.android.networking.interfaces.RequestFactory, arg4: java.util.List |  |
| [process](#d3ef79c0a6506390) | arg0: com.linkedin.android.networking.interfaces.RawResponse, arg1: com.linkedin.android.networking.request.AbstractRequest, arg2: byte[] |  |

<a id="a4844ade91550329"></a>

## code

DEX: `classes5.dex`. Return: `int`.

```text
Lcom/linkedin/android/networking/BaseLinkedInNetwork$2;->code()I
```


<a id="ee9357e97817689e"></a>

## contentLength

DEX: `classes5.dex`. Return: `long`.

```text
Lcom/linkedin/android/networking/BaseLinkedInNetwork$2;->contentLength()J
```


<a id="8de71ff1367a0d46"></a>

## getHeader

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/networking/BaseLinkedInNetwork$2;->getHeader(Ljava/lang/String;)Ljava/lang/String;
```


<a id="be8b33b33f506560"></a>

## getRedirectUrl

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/networking/BaseLinkedInNetwork$2;->getRedirectUrl()Ljava/lang/String;
```


<a id="c865df6818200afa"></a>

## headers

DEX: `classes5.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/networking/BaseLinkedInNetwork$2;->headers()Ljava/util/Map;
```


<a id="11a0925497cbb470"></a>

## requestHeaders

DEX: `classes5.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/networking/BaseLinkedInNetwork$2;->requestHeaders()Ljava/util/Map;
```


<a id="6e5e1e29c243e9c0"></a>

## onError

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork$1;->onError(Lcom/linkedin/android/networking/interfaces/RawResponse;Lcom/linkedin/android/networking/NetworkRequestException;)V
```


<a id="84a281d0f9714cca"></a>

## onPreExecute

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.request.RequestExecutionContext`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork$1;->onPreExecute(Lcom/linkedin/android/networking/request/AbstractRequest;)Lcom/linkedin/android/networking/request/RequestExecutionContext;
```


<a id="0ada8dc84f1ed946"></a>

## onResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork$1;->onResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="a672d00336662757"></a>

## run

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork$3;->run()V
```


<a id="072a704cdba802d7"></a>

## handleFailureResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork;->handleFailureResponse(Lcom/linkedin/android/networking/request/AbstractRequest;ILcom/linkedin/android/networking/interfaces/RawResponse;Lcom/linkedin/android/networking/NetworkRequestException;)V
```


<a id="365389bd632eeac5"></a>

## handleSuccessResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork;->handleSuccessResponse(Lcom/linkedin/android/networking/request/AbstractRequest;Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="4fc6c388c5437b07"></a>

## onRequestPreExecute

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.request.RequestExecutionContext`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork;->onRequestPreExecute(Lcom/linkedin/android/networking/request/AbstractRequest;)Lcom/linkedin/android/networking/request/RequestExecutionContext;
```


<a id="41fe4afcc9322b91"></a>

## performRequestAsync

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork;->performRequestAsync(Lcom/linkedin/android/networking/request/AbstractRequest;)V
```


<a id="e384fdbae8cebf15"></a>

## recordRequestEnd

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork;->recordRequestEnd(Lcom/linkedin/android/networking/request/AbstractRequest;Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="45139b3910fcd376"></a>

## responseWithCachedBody

DEX: `classes5.dex`. Return: `androidx.core.util.Pair`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork;->responseWithCachedBody(Lcom/linkedin/android/networking/interfaces/RawResponse;)Landroidx/core/util/Pair;
```


<a id="755f8afc31de46c4"></a>

## triggerAntiAbuseListener

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork;->triggerAntiAbuseListener(Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="8a98ca571695103d"></a>

## triggerPostLoginChallengeListener

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LinkedInNetwork;->triggerPostLoginChallengeListener(Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="e9559f9317a8aa29"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/LongPollStreamNetworkClient;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/networking/interfaces/RequestFactory;)V
```


<a id="402e6602fcae8c24"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/NetworkClient;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;Ljava/util/concurrent/ExecutorService;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/antiabuse/AntiAbuseListenerImpl;Lcom/linkedin/android/networking/postloginchallenge/PostLoginChallengeListener;Z)V
```


<a id="8621947c117e2e9b"></a>

## add

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/NetworkClient;->add(Lcom/linkedin/android/networking/request/AbstractRequest;)V
```


<a id="a413959ade01ec79"></a>

## execute

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/android/networking/NetworkClient;->execute(Lcom/linkedin/android/networking/request/AbstractRequest;)Lcom/linkedin/android/networking/interfaces/RawResponse;
```


<a id="40103ce9d5035603"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/connectivity/ConnectionMonitor;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;)V
```


<a id="d6663cab8ba85da9"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;-><clinit>()V
```


<a id="db45b0bdec3b4274"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;-><init>(Lcom/linkedin/android/networking/cookies/PersistentCookieStore;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/mob/tracking`.

<a id="c2a5a1a5bdbc6051"></a>

## readCookieHeaders

DEX: `classes4.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;->readCookieHeaders(Ljava/net/URI;ZZ)Ljava/util/Map;
```


<a id="5fec27f4f2696b4d"></a>

## persistCookies

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/networking/cookies/PersistentCookieStore;->persistCookies(Ljava/net/URI;Ljava/util/SortedSet;)Z
```


<a id="c14084c1d2828788"></a>

## removeAll

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/networking/cookies/PersistentCookieStore;->removeAll()Z
```


<a id="25ccba5468b94656"></a>

## save

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/cookies/TraceContextCookieHelper;->save(Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;Ljava/net/URI;Ljava/lang/String;)V
```


<a id="39a839567c4f1603"></a>

## setDefaults

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/cookies/devsetting/CookieEditDialogFragment;->setDefaults()V
```

Path/URL literals (presence does not prove endpoint use): `/`, `https://www.linkedin.com`.

<a id="a6fff5a17d6499bd"></a>

## addHTTP

DEX: `classes5.dex`. Return: `java.net.URI`.

```text
Lcom/linkedin/android/networking/cookies/devsetting/CookieUtil;->addHTTP(Ljava/lang/String;)Ljava/net/URI;
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="681e4aabe32f82f7"></a>

## shouldOverrideUrlLoading

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/networking/cookies/devsetting/qei/QeiConsoleWebViewFragment$QeiConsoleWebViewClient;->shouldOverrideUrlLoading(Landroid/webkit/WebView;Landroid/webkit/WebResourceRequest;)Z
```

Path/URL literals (presence does not prove endpoint use): `https://qei.www.linkedin-ei.com/qd/`.

<a id="b12de764302eed12"></a>

## onCreateView

DEX: `classes6.dex`. Return: `android.view.View`.

```text
Lcom/linkedin/android/networking/cookies/devsetting/qei/QeiConsoleWebViewFragment;->onCreateView(Landroid/view/LayoutInflater;Landroid/view/ViewGroup;Landroid/os/Bundle;)Landroid/view/View;
```

Path/URL literals (presence does not prove endpoint use): `https://qei.www.linkedin-ei.com/qd/`.

<a id="92ab3daaf894438b"></a>

## onCreateDialog

DEX: `classes4.dex`. Return: `android.app.Dialog`.

```text
Lcom/linkedin/android/networking/debug/ConfigureTraceDataContextCookieFragment;->onCreateDialog(Landroid/os/Bundle;)Landroid/app/Dialog;
```


<a id="365cbff82af04ee8"></a>

## logRequest

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/debug/CurlRequestLog;->logRequest(Lcom/linkedin/android/networking/request/AbstractRequest;Ljava/util/Map;)V
```


<a id="06b783892ffa6805"></a>

## onRequest

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/debug/disruption/DelayDisruption$1;->onRequest(Lcom/linkedin/android/networking/request/AbstractRequest;)V
```


<a id="cade3fa645257b38"></a>

## shouldDisrupt

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/networking/debug/disruption/LocalDisruption;->shouldDisrupt(Lcom/linkedin/android/networking/request/AbstractRequest;)Z
```


<a id="50e75dae8c088fa1"></a>

## onResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/debug/disruption/MinimumDisruption$1;->onResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="0a493ccf55a99863"></a>

## getDisruptionCallback

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.debug.disruption.RequestDisruptionDelegate`.

```text
Lcom/linkedin/android/networking/debug/disruption/MinimumDisruption;->getDisruptionCallback(Lcom/linkedin/android/networking/request/AbstractRequest;)Lcom/linkedin/android/networking/debug/disruption/RequestDisruptionDelegate;
```


<a id="f67b0f9e197a3dec"></a>

## shouldDisrupt

DEX: `classes5.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/networking/debug/disruption/ServerDisruption;->shouldDisrupt(Lcom/linkedin/android/networking/request/AbstractRequest;)Z
```


<a id="58f0467c11d13161"></a>

## onResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/debug/disruption/SlowNetworkDisruption$1;->onResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="ad683b28e3a9ec95"></a>

## shouldDisrupt

DEX: `classes5.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/networking/debug/disruption/SlowNetworkDisruption;->shouldDisrupt(Lcom/linkedin/android/networking/request/AbstractRequest;)Z
```


<a id="89f4e18709e402e0"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngine$Callback;-><init>(Lcom/linkedin/android/networking/request/RequestExecutionContext;Lcom/linkedin/android/networking/engines/cronet/MessageLoopResponseInputStream;)V
```


<a id="a841c80c231a8a57"></a>

## getRawResponse

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.net.NetworkResponseListener$1`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngine$Callback;->getRawResponse(Lorg/chromium/net/UrlResponseInfo;)Lcom/linkedin/android/datamanager/net/NetworkResponseListener$1;
```


<a id="0f7e96d8b114c706"></a>

## onCanceled

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngine$Callback;->onCanceled(Lorg/chromium/net/UrlRequest;Lorg/chromium/net/UrlResponseInfo;)V
```


<a id="b040eb03b1792ce3"></a>

## onFailed

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngine$Callback;->onFailed(Lorg/chromium/net/UrlRequest;Lorg/chromium/net/UrlResponseInfo;Lorg/chromium/net/CronetException;)V
```


<a id="b3465e20fffcbf75"></a>

## onRedirectReceived

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngine$Callback;->onRedirectReceived(Lorg/chromium/net/UrlRequest;Lorg/chromium/net/UrlResponseInfo;Ljava/lang/String;)V
```


<a id="5670628015eaf1aa"></a>

## onResponseStarted

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngine$Callback;->onResponseStarted(Lorg/chromium/net/UrlRequest;Lorg/chromium/net/UrlResponseInfo;)V
```


<a id="b7188ee2ef3a991f"></a>

## onSucceeded

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngine$Callback;->onSucceeded(Lorg/chromium/net/UrlRequest;Lorg/chromium/net/UrlResponseInfo;)V
```


<a id="10566c5329fd49d8"></a>

## recordNetworkRequestEnd

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngine$Callback;->recordNetworkRequestEnd()V
```


<a id="61121c0e83444a73"></a>

## intercept

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngineWithoutExecution$$ExternalSyntheticLambda0;->intercept(Landroidx/media3/common/util/GlProgram;)Lcom/linkedin/android/networking/interfaces/RawResponse;
```


<a id="b7df01b15c2ecfe7"></a>

## onRequestFinished

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngineWithoutExecution$1;->onRequestFinished(Lorg/chromium/net/impl/zzet;)V
```


<a id="bc764627a0f79d57"></a>

## init

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngineWithoutExecution;->init()V
```


<a id="df59671221e60fa6"></a>

## performBlockingRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngineWithoutExecution;->performBlockingRequest(ILcom/linkedin/android/networking/request/RequestExecutionContext;Z)Lcom/linkedin/android/networking/interfaces/RawResponse;
```


<a id="389e166c5ce94687"></a>

## runCronetRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngineWithoutExecution;->runCronetRequest(ILcom/linkedin/android/networking/request/RequestExecutionContext;Z)Lcom/linkedin/android/networking/interfaces/RawResponse;
```


<a id="f87041c6ef170b13"></a>

## seedBrowserIdCookie

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetNetworkEngineWithoutExecution;->seedBrowserIdCookie(Ljava/lang/String;)V
```


<a id="5f497c3ad63f0e59"></a>

## executeRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.net.NetworkResponseListener$1`.

```text
Lcom/linkedin/android/networking/engines/cronet/CronetRequestRunner;->executeRequest(Lcom/linkedin/android/networking/request/RequestExecutionContext;ZLorg/chromium/net/ExperimentalCronetEngine;Lcom/linkedin/android/networking/util/DirectByteBufferPoolProvider$DefaultDirectByteBufferPoolProvider;)Lcom/linkedin/android/datamanager/net/NetworkResponseListener$1;
```


<a id="6679ea49999a484b"></a>

## close

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/RequestBodyUploadDataProvider;->close()V
```


<a id="8f11f9b40eebc0ab"></a>

## getLength

DEX: `classes7.dex`. Return: `long`.

```text
Lcom/linkedin/android/networking/engines/cronet/RequestBodyUploadDataProvider;->getLength()J
```


<a id="2b54f19068b32413"></a>

## read

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/RequestBodyUploadDataProvider;->read(Lorg/chromium/net/UploadDataSink;Ljava/nio/ByteBuffer;)V
```


<a id="563f8f7724de508e"></a>

## rewind

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/engines/cronet/RequestBodyUploadDataProvider;->rewind(Lorg/chromium/net/UploadDataSink;)V
```


<a id="8c0465f1b6126a52"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/GrpcChannelProvider;-><clinit>()V
```


<a id="d798ff874e942422"></a>

## <clinit>

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/GrpcHeaders;-><clinit>()V
```


<a id="38f503c64566e95c"></a>

## start

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/GrpcResponseCaptureInterceptor$interceptCall$1;->start(Lio/grpc/ClientCall$Listener;Lio/grpc/Metadata;)V
```


<a id="781e2dedb5aac226"></a>

## interceptCall

DEX: `classes5.dex`. Return: `io.grpc.ClientCall`.

```text
Lcom/linkedin/android/networking/grpc/GrpcResponseCaptureInterceptor;->interceptCall(Lio/grpc/MethodDescriptor;Lio/grpc/CallOptions;Lio/grpc/Channel;)Lio/grpc/ClientCall;
```


<a id="5b44833af77fdd5b"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/GrpcStatusMapper;-><clinit>()V
```


<a id="23b96ab712dc66d3"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/GrpcStreamingBufferSource$Frame$End;-><clinit>()V
```


<a id="0a18d2e8b355e702"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/GrpcStreamingBufferSource;-><init>()V
```


<a id="87d8602cbac88672"></a>

## nextInputStreamBuffer

DEX: `classes5.dex`. Return: `java.nio.ByteBuffer`.

```text
Lcom/linkedin/android/networking/grpc/GrpcStreamingBufferSource;->nextInputStreamBuffer()Ljava/nio/ByteBuffer;
```


<a id="4749bbf7d7312288"></a>

## read

DEX: `classes5.dex`. Return: `int`.

```text
Lcom/linkedin/android/networking/grpc/GrpcStreamingBufferSource;->read()I
```


<a id="9bda78c398c03bbf"></a>

## read

DEX: `classes5.dex`. Return: `int`.

```text
Lcom/linkedin/android/networking/grpc/GrpcStreamingBufferSource;->read([BII)I
```


<a id="e592abb3fa833859"></a>

## getHeader

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/networking/grpc/GrpcStreamingRawResponse;->getHeader(Ljava/lang/String;)Ljava/lang/String;
```


<a id="b608c0195144d93c"></a>

## headers

DEX: `classes5.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/networking/grpc/GrpcStreamingRawResponse;->headers()Ljava/util/Map;
```


<a id="ce8f1a35cbe7fe24"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient$BytesMarshaller;-><clinit>()V
```


<a id="d2484dc3eb095baf"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient$Companion;-><init>(I)V
```


<a id="017526ff2010fd6a"></a>

## onCompleted

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient$dispatchStreaming$observer$1;->onCompleted()V
```


<a id="91e5bce615d74ce9"></a>

## onError

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient$dispatchStreaming$observer$1;->onError(Lio/grpc/StatusRuntimeException;)V
```


<a id="b4e91dc517bafeaf"></a>

## onNext

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient$dispatchStreaming$observer$1;->onNext(Ljava/lang/Object;)V
```


<a id="bdf95e199f7a557b"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient;-><clinit>()V
```


<a id="48756806edd7eb96"></a>

## deliverFailure

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient;->deliverFailure(Lcom/linkedin/android/networking/request/AbstractRequest;ILcom/linkedin/android/networking/interfaces/RawResponse;Lcom/linkedin/android/networking/NetworkRequestException;)V
```


<a id="afe99b8651e64e44"></a>

## deliverSuccess

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient;->deliverSuccess(Lcom/linkedin/android/networking/request/AbstractRequest;Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="855382313c82bf3b"></a>

## dispatchUnary

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient;->dispatchUnary(Lcom/linkedin/android/networking/grpc/GrpcMethodRoute;Lio/grpc/ClientCall;[BLjava/util/LinkedHashMap;Lcom/linkedin/android/networking/grpc/GrpcHeaderHolder;Lio/grpc/Context$CancellableContext;Landroidx/navigation/NavDeepLinkBuilder;)Lcom/linkedin/android/networking/interfaces/RawResponse;
```


<a id="2142375545d4fbc9"></a>

## execute$networking_grpc

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient;->execute$networking_grpc(Lcom/linkedin/android/networking/request/AbstractRequest;Ljava/util/LinkedHashMap;)Lcom/linkedin/android/networking/interfaces/RawResponse;
```


<a id="a80b42f95df08cfb"></a>

## handleResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient;->handleResponse(Lcom/linkedin/android/networking/request/AbstractRequest;Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="b221963d106ecefc"></a>

## requestHeaders

DEX: `classes5.dex`. Return: `java.util.LinkedHashMap`.

```text
Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient;->requestHeaders(Lcom/linkedin/android/networking/request/AbstractRequest;)Ljava/util/LinkedHashMap;
```


<a id="75da30784a1894f8"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/interfaces/MultipartRequestBodyBuilder$1;-><init>(Lcoil3/disk/DiskLruCache$Editor;)V
```


<a id="48b5f0a1aac940e0"></a>

## getAggregateBody

DEX: `classes4.dex`. Return: `androidx.core.util.Pair`.

```text
Lcom/linkedin/android/networking/interfaces/MultipartRequestBodyBuilder$1;->getAggregateBody()Landroidx/core/util/Pair;
```


<a id="acc64fe773a733e9"></a>

## rewind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/interfaces/MultipartRequestBodyBuilder$1;->rewind()V
```


<a id="86ca100a8aeeb165"></a>

## requestDidEnd

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/interfaces/PerfEventListener;->requestDidEnd(JJJLjava/lang/String;Ljava/lang/String;)V
```


<a id="1f30f18cc4e3410d"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/request/AbstractRequest;-><init>(ILjava/lang/String;Lcom/linkedin/android/networking/interfaces/ResponseListener;Lcom/linkedin/android/networking/interfaces/RequestDelegate;Lcom/linkedin/android/networking/interfaces/PerfEventListener;Lcom/linkedin/android/networking/interfaces/RequestBody;)V
```


<a id="fe383c8b04ffe416"></a>

## cancel

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/request/AbstractRequest;->cancel()V
```


<a id="2a51e69fd3976ee9"></a>

## getBody

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.interfaces.RequestBody`.

```text
Lcom/linkedin/android/networking/request/AbstractRequest;->getBody()Lcom/linkedin/android/networking/interfaces/RequestBody;
```


<a id="b678259e3a2b6357"></a>

## getHeaders

DEX: `classes5.dex`. Return: `androidx.collection.ArrayMap`.

```text
Lcom/linkedin/android/networking/request/AbstractRequest;->getHeaders()Landroidx/collection/ArrayMap;
```


<a id="26dacb5ddd86871b"></a>

## getMethod

DEX: `classes5.dex`. Return: `int`.

```text
Lcom/linkedin/android/networking/request/AbstractRequest;->getMethod()I
```


<a id="79cf9c9a034f8d30"></a>

## getUrl

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/networking/request/AbstractRequest;->getUrl()Ljava/lang/String;
```


<a id="2330c25f3ab458c7"></a>

## create

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.request.LinkedInRequestBodyFactory$ByteArrayRequestBody`.

```text
Lcom/linkedin/android/networking/request/LinkedInRequestBodyFactory;->create(Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/android/networking/request/LinkedInRequestBodyFactory$ByteArrayRequestBody;
```


<a id="7e5a104c8bea1f96"></a>

## create

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.request.LinkedInRequestBodyFactory$ByteArrayRequestBody`.

```text
Lcom/linkedin/android/networking/request/LinkedInRequestBodyFactory;->create(Ljava/lang/String;Z[B)Lcom/linkedin/android/networking/request/LinkedInRequestBodyFactory$ByteArrayRequestBody;
```


<a id="939af2520e965a3b"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/request/RequestDelegateBuilder;-><init>()V
```


<a id="72de29dffe8b39b3"></a>

## create

DEX: `classes5.dex`. Return: `com.linkedin.android.networking.request.RequestDelegateBuilder`.

```text
Lcom/linkedin/android/networking/request/RequestDelegateBuilder;->create()Lcom/linkedin/android/networking/request/RequestDelegateBuilder;
```


<a id="d835c745f7df261b"></a>

## setParams

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/request/RequestDelegateBuilder;->setParams(Landroidx/collection/ArrayMap;)V
```


<a id="f3c648dfa21a5b7f"></a>

## parseBytes

DEX: `classes2.dex`. Return: `byte[]`.

```text
Lcom/linkedin/android/networking/response/RawResponseParseUtils;->parseBytes(Lcom/linkedin/android/networking/interfaces/RawResponse;)[B
```


<a id="726e0f3ce13a0f92"></a>

## parseString

DEX: `classes2.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/networking/response/RawResponseParseUtils;->parseString(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/String;
```


<a id="ec932a4633cbf39d"></a>

## getContentLength

DEX: `classes5.dex`. Return: `long`.

```text
Lcom/linkedin/android/networking/util/HeaderUtil;->getContentLength(Lcom/linkedin/android/networking/interfaces/RawResponse;)J
```


<a id="d8e67a8b7b8900e9"></a>

## getResponseHeaderSize

DEX: `classes5.dex`. Return: `long`.

```text
Lcom/linkedin/android/networking/util/HeaderUtil;->getResponseHeaderSize(Lcom/linkedin/android/networking/interfaces/RawResponse;)J
```


<a id="20705573711a4290"></a>

## getTreeId

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/networking/util/HeaderUtil;->getTreeId(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/String;
```


<a id="9fd2789caea62e25"></a>

## setDefaultHeaders

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/util/HeaderUtil;->setDefaultHeaders(Ljava/util/Map;Landroid/content/Context;Lcom/linkedin/android/networking/AppConfig;)V
```


<a id="2751d4af21bd90bc"></a>

## getTunnelRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/networking/util/QueryTunnelUtil;->getTunnelRequest(Lcom/linkedin/android/networking/request/AbstractRequest;Landroid/content/Context;ILcom/linkedin/android/networking/interfaces/RequestFactory;Ljava/util/List;)Lcom/linkedin/android/networking/request/AbstractRequest;
```


<a id="d3ef79c0a6506390"></a>

## process

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/networking/util/StatusCodeRegistry;->process(Lcom/linkedin/android/networking/interfaces/RawResponse;Lcom/linkedin/android/networking/request/AbstractRequest;[B)V
```
