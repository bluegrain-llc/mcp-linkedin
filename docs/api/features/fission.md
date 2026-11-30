# fission: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [run](#d9a494e8005bd5f6) |  |  |
| [<init>](#51f8009e560e5ce0) | arg0: com.linkedin.android.infra.data.FlagshipCacheManager, arg1: java.util.concurrent.ExecutorService, arg2: com.linkedin.android.fission.interfaces.FissionDataReaderFactory, arg3: com.google.android.gms.auth.zzg, arg4: com.google.mlkit.vision.text.internal.zzr, arg5: com.linkedin.android.liauthlib.sso.LiSSOHelper$1 |  |
| [callListener](#eba13ed9d3ef3ca7) | arg0: com.linkedin.android.datamanager.DataRequestWrapper, arg1: com.google.firebase.messaging.Store$Token, arg2: com.linkedin.data.lite.RecordTemplate, arg3: com.linkedin.android.fission.FissionException |  |
| [<init>](#cbc681e2d90ee1c8) | arg0: java.lang.String |  |
| [clear](#6bbe3b8192a68130) |  |  |
| [get](#5aa3287ea79ad655) | arg0: java.lang.String, arg1: com.linkedin.android.fission.interfaces.FissionTransaction |  |
| [put](#f47bb1cf1221bc59) | arg0: java.lang.String, arg1: java.nio.ByteBuffer, arg2: com.linkedin.android.fission.interfaces.FissionTransaction |  |
| [remove](#e7823a3aa357bacd) | arg0: java.lang.String, arg1: com.linkedin.android.fission.interfaces.FissionTransaction |  |

<a id="d9a494e8005bd5f6"></a>

## run

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/fission/FissionDataStore$$ExternalSyntheticLambda0;->run()V
```


<a id="51f8009e560e5ce0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/fission/FissionDataStore;-><init>(Lcom/linkedin/android/infra/data/FlagshipCacheManager;Ljava/util/concurrent/ExecutorService;Lcom/linkedin/android/fission/interfaces/FissionDataReaderFactory;Lcom/google/android/gms/auth/zzg;Lcom/google/mlkit/vision/text/internal/zzr;Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;)V
```


<a id="eba13ed9d3ef3ca7"></a>

## callListener

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/fission/FissionDataStore;->callListener(Lcom/linkedin/android/datamanager/DataRequestWrapper;Lcom/google/firebase/messaging/Store$Token;Lcom/linkedin/data/lite/RecordTemplate;Lcom/linkedin/android/fission/FissionException;)V
```


<a id="cbc681e2d90ee1c8"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/fission/FissionException;-><init>(Ljava/lang/String;)V
```


<a id="6bbe3b8192a68130"></a>

## clear

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/fission/FissionLMDBCache;->clear()V
```


<a id="5aa3287ea79ad655"></a>

## get

DEX: `classes3.dex`. Return: `java.nio.ByteBuffer`.

```text
Lcom/linkedin/android/fission/FissionLMDBCache;->get(Ljava/lang/String;Lcom/linkedin/android/fission/interfaces/FissionTransaction;)Ljava/nio/ByteBuffer;
```


<a id="f47bb1cf1221bc59"></a>

## put

DEX: `classes3.dex`. Return: `java.nio.ByteBuffer`.

```text
Lcom/linkedin/android/fission/FissionLMDBCache;->put(Ljava/lang/String;Ljava/nio/ByteBuffer;Lcom/linkedin/android/fission/interfaces/FissionTransaction;)Ljava/nio/ByteBuffer;
```


<a id="e7823a3aa357bacd"></a>

## remove

DEX: `classes3.dex`. Return: `java.nio.ByteBuffer`.

```text
Lcom/linkedin/android/fission/FissionLMDBCache;->remove(Ljava/lang/String;Lcom/linkedin/android/fission/interfaces/FissionTransaction;)Ljava/nio/ByteBuffer;
```
