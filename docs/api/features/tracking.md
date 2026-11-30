# tracking: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<clinit>](#1cef4661340bb615) |  |  |
| [getStore](#626cc53db4bf9ea1) |  |  |
| [startPeriodicUploadToNetwork](#9f410a37b96748aa) |  |  |
| [postData](#efb0b025b7ddceb3) | arg0: com.google.firebase.messaging.Metadata, arg1: com.linkedin.android.litrackingcomponents.network.IResponseHandler |  |
| [drainBatch](#cb9d93a1643c7bca) |  |  |
| [executeBatchSend](#c38f4beca7ac002a) | arg0: java.util.List |  |
| [createEventDispatcher](#c63b84239578ae91) | arg0: java.lang.String, arg1: int, arg2: java.lang.String, arg3: com.linkedin.android.networking.NetworkClient, arg4: com.linkedin.android.litrackinggrpc.generated.proto.com.linkedin.tracking.ClientContext |  |
| [doWork](#0430972dfc918fd3) |  |  |
| [drainAllTransportQueues](#cd89334af234890d) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.tracking.grpc.transport.TrackerTarget |  |

<a id="1cef4661340bb615"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/tracking/GeneratedTransportConfigs;-><clinit>()V
```


<a id="626cc53db4bf9ea1"></a>

## getStore

DEX: `classes4.dex`. Return: `androidx.media3.container.Mp4Box`.

```text
Lcom/linkedin/android/tracking/sensor/MetricsSensor;->getStore()Landroidx/media3/container/Mp4Box;
```

Path/URL literals (presence does not prove endpoint use): `/sensorCollect`, `https://www.linkedin-ei.com`, `https://www.linkedin.com`.

<a id="9f410a37b96748aa"></a>

## startPeriodicUploadToNetwork

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/tracking/sensor/MetricsSensor;->startPeriodicUploadToNetwork()V
```

Path/URL literals (presence does not prove endpoint use): `/sensorCollect`, `https://www.linkedin-ei.com`, `https://www.linkedin.com`.

<a id="efb0b025b7ddceb3"></a>

## postData

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/tracking/v2/network/LiTrackingNetworkStack;->postData(Lcom/google/firebase/messaging/Metadata;Lcom/linkedin/android/litrackingcomponents/network/IResponseHandler;)V
```


<a id="cb9d93a1643c7bca"></a>

## drainBatch

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/tracking/grpc/transport/restproxy/ForegroundEventFlusher;->drainBatch()V
```


<a id="c38f4beca7ac002a"></a>

## executeBatchSend

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/tracking/grpc/transport/restproxy/RestProxyNetworkUtil;->executeBatchSend(Ljava/util/List;)Lcom/linkedin/android/networking/interfaces/RawResponse;
```

Model declarations: `Lcom/linkedin/tracking/grpc/transport/restproxy/RestProxyNetworkUtil;`. See the model inventory for field types.

<a id="c63b84239578ae91"></a>

## createEventDispatcher

DEX: `classes7.dex`. Return: `androidx.media3.common.util.GlProgram`.

```text
Lcom/linkedin/tracking/grpc/transport/restproxy/worker/RestProxyWorker;->createEventDispatcher(Ljava/lang/String;ILjava/lang/String;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/litrackinggrpc/generated/proto/com/linkedin/tracking/ClientContext;)Landroidx/media3/common/util/GlProgram;
```


<a id="0430972dfc918fd3"></a>

## doWork

DEX: `classes7.dex`. Return: `androidx.work.ListenableWorker$Result`.

```text
Lcom/linkedin/tracking/grpc/transport/restproxy/worker/RestProxyWorker;->doWork()Landroidx/work/ListenableWorker$Result;
```


<a id="cd89334af234890d"></a>

## drainAllTransportQueues

DEX: `classes7.dex`. Return: `androidx.work.ListenableWorker$Result`.

```text
Lcom/linkedin/tracking/grpc/transport/restproxy/worker/RestProxyWorker;->drainAllTransportQueues(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/tracking/grpc/transport/TrackerTarget;)Landroidx/work/ListenableWorker$Result;
```
