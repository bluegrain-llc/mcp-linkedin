# upload: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invoke](#f55471be75f6853d) |  |  |
| [<init>](#a3cd0667fa83c917) | arg0: android.content.Context, arg1: com.linkedin.android.networking.AppConfig, arg2: com.linkedin.android.upload.util.LocalUriUtil, arg3: radiography.AttributeAppendable, arg4: com.linkedin.android.upload.request.MediaUploadRequestFactory |  |
| [<init>](#35cc474567eb4d5c) | arg0: android.content.Context, arg1: com.linkedin.android.networking.AppConfig, arg2: com.linkedin.android.upload.util.LocalUriUtil, arg3: radiography.AttributeAppendable, arg4: com.linkedin.android.upload.request.MediaUploadRequestFactory, arg5: com.linkedin.android.upload.DynamicUploadV2Config |  |
| [executeAsyncChunkUploadNetworkCall](#f75e4c53029faff0) | arg0: com.linkedin.android.upload.dynamic.tus.TusPhase, arg1: org.chromium.net.zzn, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [invoke](#276c440813e4b85b) |  |  |
| [invoke](#1eb5e39d6d8a7406) | arg0: java.lang.Object |  |
| [executeAsyncNetworkRequest](#fff979854f563899) | arg0: com.linkedin.android.upload.dynamic.tus.TusPhase, arg1: com.linkedin.android.networking.interfaces.RequestDelegate, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [finalizeSession$suspendImpl](#843d1221903fbb3e) | arg0: com.linkedin.android.upload.dynamic.tus.TusClient, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [initSession$suspendImpl](#6909a4aa5466fef1) | arg0: com.linkedin.android.upload.dynamic.tus.TusClient, arg1: boolean, arg2: boolean, arg3: java.util.LinkedHashMap, arg4: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [<init>](#31cbd5882f8a0598) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [getAbsoluteRequest](#db525383052fdee5) | arg0: int, arg1: java.lang.String, arg2: com.linkedin.android.networking.interfaces.ResponseListener, arg3: android.content.Context, arg4: com.linkedin.android.networking.interfaces.RequestDelegate |  |
| [getRelativeRequest](#7ba7e82cd6d91da2) | arg0: int, arg1: java.lang.String, arg2: com.linkedin.android.networking.interfaces.ResponseListener, arg3: android.content.Context, arg4: com.linkedin.android.networking.interfaces.RequestDelegate |  |
| [getType](#529b78fc8364b3aa) |  |  |
| [onFailure](#2df632b53fe261d7) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map, arg3: java.io.IOException |  |
| [parseErrorResponse](#765d8f1e59be3d8b) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#3eef60fb83182d81) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [cancel](#5cfb8ea0126f8b0c) | arg0: java.lang.String |  |
| [submit](#04717bbab22ac213) | arg0: android.net.Uri, arg1: java.util.ArrayList, arg2: com.linkedin.android.upload.UploadListener |  |
| [<init>](#3cfd8f367733ace8) | arg0: com.linkedin.android.upload.UploadListener, arg1: java.util.ArrayList |  |

<a id="f55471be75f6853d"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/dynamic/DynamicUploadClientFactory$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="a3cd0667fa83c917"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/upload/dynamic/DynamicUploader;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/upload/util/LocalUriUtil;Lradiography/AttributeAppendable;Lcom/linkedin/android/upload/request/MediaUploadRequestFactory;)V
```


<a id="35cc474567eb4d5c"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/upload/dynamic/DynamicV2Uploader;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/upload/util/LocalUriUtil;Lradiography/AttributeAppendable;Lcom/linkedin/android/upload/request/MediaUploadRequestFactory;Lcom/linkedin/android/upload/DynamicUploadV2Config;)V
```


<a id="f75e4c53029faff0"></a>

## executeAsyncChunkUploadNetworkCall

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/dynamic/tus/TusChunkUploader;->executeAsyncChunkUploadNetworkCall(Lcom/linkedin/android/upload/dynamic/tus/TusPhase;Lorg/chromium/net/zzn;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="276c440813e4b85b"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/dynamic/tus/TusClient$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="1eb5e39d6d8a7406"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/dynamic/tus/TusClient$executeAsyncNetworkRequest$2$1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="fff979854f563899"></a>

## executeAsyncNetworkRequest

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/dynamic/tus/TusClient;->executeAsyncNetworkRequest(Lcom/linkedin/android/upload/dynamic/tus/TusPhase;Lcom/linkedin/android/networking/interfaces/RequestDelegate;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="843d1221903fbb3e"></a>

## finalizeSession$suspendImpl

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/dynamic/tus/TusClient;->finalizeSession$suspendImpl(Lcom/linkedin/android/upload/dynamic/tus/TusClient;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="6909a4aa5466fef1"></a>

## initSession$suspendImpl

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/dynamic/tus/TusClient;->initSession$suspendImpl(Lcom/linkedin/android/upload/dynamic/tus/TusClient;ZZLjava/util/LinkedHashMap;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="31cbd5882f8a0598"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/upload/dynamic/tus/TusHttpResponse;-><init>(Lcom/linkedin/android/networking/interfaces/RawResponse;)V
```


<a id="db525383052fdee5"></a>

## getAbsoluteRequest

DEX: `classes7.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/upload/request/MediaUploadRequestFactory;->getAbsoluteRequest(ILjava/lang/String;Lcom/linkedin/android/networking/interfaces/ResponseListener;Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/RequestDelegate;)Lcom/linkedin/android/networking/request/AbstractRequest;
```


<a id="7ba7e82cd6d91da2"></a>

## getRelativeRequest

DEX: `classes7.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/upload/request/MediaUploadRequestFactory;->getRelativeRequest(ILjava/lang/String;Lcom/linkedin/android/networking/interfaces/ResponseListener;Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/RequestDelegate;)Lcom/linkedin/android/networking/request/AbstractRequest;
```


<a id="529b78fc8364b3aa"></a>

## getType

DEX: `classes7.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/upload/request/UploadRequestBody;->getType()Ljava/lang/String;
```


<a id="2df632b53fe261d7"></a>

## onFailure

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/upload/simple/SimpleUploader$UploadResultListener;->onFailure(ILjava/lang/Object;Ljava/util/Map;Ljava/io/IOException;)V
```


<a id="765d8f1e59be3d8b"></a>

## parseErrorResponse

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/simple/SimpleUploader$UploadResultListener;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="3eef60fb83182d81"></a>

## parseSuccessResponse

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/upload/simple/SimpleUploader$UploadResultListener;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="5cfb8ea0126f8b0c"></a>

## cancel

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/upload/simple/SimpleUploader;->cancel(Ljava/lang/String;)V
```


<a id="04717bbab22ac213"></a>

## submit

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/upload/simple/SimpleUploader;->submit(Landroid/net/Uri;Ljava/util/ArrayList;Lcom/linkedin/android/upload/UploadListener;)Ljava/lang/String;
```


<a id="3cfd8f367733ace8"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/upload/simple/UploadContext;-><init>(Lcom/linkedin/android/upload/UploadListener;Ljava/util/ArrayList;)V
```
