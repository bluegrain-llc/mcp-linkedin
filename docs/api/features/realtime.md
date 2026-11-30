# realtime: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#2b7fb9cdcc7c143d) | arg0: android.content.Context, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.networking.AppConfig, arg3: java.lang.String, arg4: com.google.firebase.messaging.GmsRpc, arg5: com.linkedin.android.realtime.api.RealTimeHeaders, arg6: com.linkedin.android.messaging.realtime.RealTimeHelper$$ExternalSyntheticLambda0, arg7: kotlin.coroutines.CoroutineContext |  |
| [<init>](#725a9e09aa3d551f) | arg0: android.content.Context, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.networking.AppConfig, arg3: java.lang.String, arg4: com.google.firebase.messaging.GmsRpc, arg5: com.linkedin.android.realtime.api.RealTimeHeaders, arg6: com.linkedin.android.messaging.realtime.RealTimeHelper$$ExternalSyntheticLambda0, arg7: com.linkedin.android.messaging.realtime.RealTimeHelper$$ExternalSyntheticLambda0 |  |
| [build](#8c329f1691059649) |  |  |
| [line](#f57afcebf1732829) | arg0: java.lang.StringBuilder |  |
| [buildAndSendRequest](#46a8be9ff0d6fcf3) | arg0: java.util.Set, arg1: radiography.AttributeAppendable, arg2: int, arg3: int |  |
| [access$200](#d9f2aee28ae58a04) | arg0: com.linkedin.android.realtime.internal.RealTimeOnlineManager |  |
| [connect](#5ae6993d5c850fab) |  |  |
| [disconnect](#e914af19d03a9d26) |  |  |
| [sendRequest](#211a4e20eedd3f02) | arg0: int, arg1: int |  |
| [subscribe](#137e4bfde423afa1) | arg0: com.linkedin.android.realtime.api.SubscriptionInfo[] |  |
| [unsubscribe](#4131e622778a8c3c) | arg0: com.linkedin.android.realtime.api.SubscriptionInfo[] |  |
| [build](#ce1dee88ec1cb7f8) | arg0: com.linkedin.data.lite.DataReader |  |

<a id="2b7fb9cdcc7c143d"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/api/FlowRealTimeSystemManager;-><init>(Landroid/content/Context;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/networking/AppConfig;Ljava/lang/String;Lcom/google/firebase/messaging/GmsRpc;Lcom/linkedin/android/realtime/api/RealTimeHeaders;Lcom/linkedin/android/messaging/realtime/RealTimeHelper$$ExternalSyntheticLambda0;Lkotlin/coroutines/CoroutineContext;)V
```


<a id="725a9e09aa3d551f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/api/LiveDataRealTimeSystemManager;-><init>(Landroid/content/Context;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/networking/AppConfig;Ljava/lang/String;Lcom/google/firebase/messaging/GmsRpc;Lcom/linkedin/android/realtime/api/RealTimeHeaders;Lcom/linkedin/android/messaging/realtime/RealTimeHelper$$ExternalSyntheticLambda0;Lcom/linkedin/android/messaging/realtime/RealTimeHelper$$ExternalSyntheticLambda0;)V
```


<a id="8c329f1691059649"></a>

## build

DEX: `classes6.dex`. Return: `com.linkedin.android.realtime.api.RealTimeConfig`.

```text
Lcom/linkedin/android/realtime/api/RealTimeConfig$Builder;->build()Lcom/linkedin/android/realtime/api/RealTimeConfig;
```


<a id="f57afcebf1732829"></a>

## line

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/internal/LegacyEventProcessor$Parser;->line(Ljava/lang/StringBuilder;)V
```

Model declarations: `Lcom/linkedin/android/realtime/realtimefrontend/CustomDecoratedEvent;`. See the model inventory for field types.

<a id="46a8be9ff0d6fcf3"></a>

## buildAndSendRequest

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/internal/RealTimeConnection;->buildAndSendRequest(Ljava/util/Set;Lradiography/AttributeAppendable;II)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/Subscription$Builder;`, `Lcom/linkedin/android/realtime/api/model/RealTimeTopic;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/realtime/realtimeFrontendSubscriptions?ids=List(`.

<a id="d9f2aee28ae58a04"></a>

## access$200

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/internal/RealTimeOnlineManager;->access$200(Lcom/linkedin/android/realtime/internal/RealTimeOnlineManager;)V
```


<a id="5ae6993d5c850fab"></a>

## connect

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/internal/RealTimeOnlineManager;->connect()V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/TopicToGraphQLQueryParamsMap$Builder;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/realtime/connect`.

<a id="e914af19d03a9d26"></a>

## disconnect

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/internal/RealTimeOnlineManager;->disconnect()V
```


<a id="211a4e20eedd3f02"></a>

## sendRequest

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/internal/ServerTimeManager;->sendRequest(II)V
```

Path/URL literals (presence does not prove endpoint use): `/realtime/realtimeFrontendTimestamp`.

<a id="137e4bfde423afa1"></a>

## subscribe

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/internal/SubscriptionManager;->subscribe([Lcom/linkedin/android/realtime/api/SubscriptionInfo;)V
```


<a id="4131e622778a8c3c"></a>

## unsubscribe

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/realtime/internal/SubscriptionManager;->unsubscribe([Lcom/linkedin/android/realtime/api/SubscriptionInfo;)V
```


<a id="ce1dee88ec1cb7f8"></a>

## build

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/realtime/realtimefrontend/CustomRealtimeEventBuilder;->build(Lcom/linkedin/data/lite/DataReader;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/ClientConnectionBuilder;`, `Lcom/linkedin/android/pegasus/gen/realtimefrontend/FailedEventBuilder;`, `Lcom/linkedin/android/pegasus/gen/realtimefrontend/HeartbeatBuilder;`. See the model inventory for field types.
