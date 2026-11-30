# imageloader: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [run](#ac0918574094ef67) |  |  |
| [-$$Nest$mlookupCache](#6c718d98bdc1ba56) | arg0: com.linkedin.android.imageloader.LiImageLoader, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.imageloader.interfaces.ImageListener, arg4: com.linkedin.android.imageloader.interfaces.PerfEventListener |  |
| [-$$Nest$monGetImageSuccess](#af05aa915098b04c) | arg0: com.linkedin.android.imageloader.LiImageLoader, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.imageloader.interfaces.ManagedBitmap, arg4: com.linkedin.android.imageloader.interfaces.ImageListener, arg5: com.linkedin.android.imageloader.interfaces.PerfEventListener, arg6: java.util.Map |  |
| [onGetImageError](#0eb7297c94e2a06d) | arg0: java.lang.String, arg1: java.lang.Exception, arg2: com.linkedin.android.imageloader.interfaces.ImageListener, arg3: com.linkedin.android.imageloader.interfaces.PerfEventListener |  |
| [cancel](#728d2a1ba310f4e8) |  |  |
| [parseErrorResponse](#82174b79d9528cd0) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#fa1c2a3d4eb741d3) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [<init>](#08c5f975e0d65524) | arg0: android.content.Context, arg1: java.lang.String, arg2: com.linkedin.android.imageloader.LiImageDecoder, arg3: com.linkedin.android.imageloader.LiImageView$3, arg4: com.linkedin.android.imageloader.interfaces.PerfEventListener |  |
| [getHeaders](#8b15c208dc492f8a) |  |  |

<a id="ac0918574094ef67"></a>

## run

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/imageloader/LiImageLoader$1;->run()V
```


<a id="6c718d98bdc1ba56"></a>

## -$$Nest$mlookupCache

DEX: `classes3.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/imageloader/LiImageLoader;->-$$Nest$mlookupCache(Lcom/linkedin/android/imageloader/LiImageLoader;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/imageloader/interfaces/ImageListener;Lcom/linkedin/android/imageloader/interfaces/PerfEventListener;)Z
```


<a id="af05aa915098b04c"></a>

## -$$Nest$monGetImageSuccess

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/imageloader/LiImageLoader;->-$$Nest$monGetImageSuccess(Lcom/linkedin/android/imageloader/LiImageLoader;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/imageloader/interfaces/ManagedBitmap;Lcom/linkedin/android/imageloader/interfaces/ImageListener;Lcom/linkedin/android/imageloader/interfaces/PerfEventListener;Ljava/util/Map;)V
```


<a id="0eb7297c94e2a06d"></a>

## onGetImageError

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/imageloader/LiImageLoader;->onGetImageError(Ljava/lang/String;Ljava/lang/Exception;Lcom/linkedin/android/imageloader/interfaces/ImageListener;Lcom/linkedin/android/imageloader/interfaces/PerfEventListener;)V
```


<a id="728d2a1ba310f4e8"></a>

## cancel

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/imageloader/LiImageRequestQueue$2;->cancel()V
```


<a id="82174b79d9528cd0"></a>

## parseErrorResponse

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/imageloader/requests/LiNetworkImageFetchRequest$ImageNetworkResponseListener;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="fa1c2a3d4eb741d3"></a>

## parseSuccessResponse

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/imageloader/requests/LiNetworkImageFetchRequest$ImageNetworkResponseListener;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="08c5f975e0d65524"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/imageloader/requests/LiNetworkImageFetchRequest;-><init>(Landroid/content/Context;Ljava/lang/String;Lcom/linkedin/android/imageloader/LiImageDecoder;Lcom/linkedin/android/imageloader/LiImageView$3;Lcom/linkedin/android/imageloader/interfaces/PerfEventListener;)V
```


<a id="8b15c208dc492f8a"></a>

## getHeaders

DEX: `classes3.dex`. Return: `androidx.collection.ArrayMap`.

```text
Lcom/linkedin/android/imageloader/requests/LiNetworkImageFetchRequest;->getHeaders()Landroidx/collection/ArrayMap;
```

Path/URL literals (presence does not prove endpoint use): `/`.
