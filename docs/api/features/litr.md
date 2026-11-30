# litr: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [isAudioIncompatible](#34230cd4c53794ba) | arg0: com.linkedin.android.litr.io.MediaExtractorMediaSource, arg1: int, arg2: java.lang.String |  |
| [transform](#05db78eba667010f) | arg0: java.lang.String, arg1: java.util.List, arg2: com.linkedin.android.litr.TransformationListener |  |
| [<clinit>](#29e44b03ace46f24) |  |  |

<a id="34230cd4c53794ba"></a>

## isAudioIncompatible

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/litr/MediaTransformer;->isAudioIncompatible(Lcom/linkedin/android/litr/io/MediaExtractorMediaSource;ILjava/lang/String;)Z
```


<a id="05db78eba667010f"></a>

## transform

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/litr/MediaTransformer;->transform(Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/litr/TransformationListener;)V
```


<a id="29e44b03ace46f24"></a>

## <clinit>

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/litr/utils/CodecUtils;-><clinit>()V
```
