# bionic: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invokeSuspend](#67f84179216fd50d) | arg0: java.lang.Object |  |
| [emitEvent$bionic_messaging_sdk_api_impl](#9d01f41f35234c7d) | arg0: com.linkedin.android.bionic.messaging.models.BionicUseCase, arg1: com.linkedin.android.bionic.messaging.models.RealtimeTopic, arg2: com.linkedin.android.realtime.internal.RealTimeOnlineManager$4, arg3: kotlin.jvm.functions.Function1, arg4: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [requestJWTAndSubscribe$bionic_messaging_sdk_api_impl](#bd34b50f11efc796) | arg0: com.linkedin.android.guide.bionic.GuideBionicMailboxProvider, arg1: com.google.firebase.messaging.GmsRpc, arg2: java.util.List, arg3: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [<clinit>](#aeaef29996220a2d) |  |  |
| [invokeSuspend](#dc9989271bd419c3) | arg0: java.lang.Object | voyagerMessagingDashMessengerConversations.65296535474ccd714fa5df07972b69a4, voyagerMessagingDashMessengerMessages.24570c83ba4719dcebf3daa0f2fe7960 |
| [mapError](#ebf4b3150c09dcb0) | arg0: com.linkedin.android.graphqldatamanager.GraphQLResponse |  |

<a id="67f84179216fd50d"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/bionic/messaging/impl/BionicMessagingRealtimeManagerImpl$subscribe$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="9d01f41f35234c7d"></a>

## emitEvent$bionic_messaging_sdk_api_impl

DEX: `classes7.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/bionic/messaging/impl/BionicMessagingRealtimeManagerImpl;->emitEvent$bionic_messaging_sdk_api_impl(Lcom/linkedin/android/bionic/messaging/models/BionicUseCase;Lcom/linkedin/android/bionic/messaging/models/RealtimeTopic;Lcom/linkedin/android/realtime/internal/RealTimeOnlineManager$4;Lkotlin/jvm/functions/Function1;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="bd34b50f11efc796"></a>

## requestJWTAndSubscribe$bionic_messaging_sdk_api_impl

DEX: `classes7.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/bionic/messaging/impl/BionicMessagingRealtimeManagerImpl;->requestJWTAndSubscribe$bionic_messaging_sdk_api_impl(Lcom/linkedin/android/guide/bionic/GuideBionicMailboxProvider;Lcom/google/firebase/messaging/GmsRpc;Ljava/util/List;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/bionic/messaging/models/RealtimeBroadcastTopic;`, `Lcom/linkedin/android/pegasus/gen/realtimefrontend/GraphQLQueryParams$Builder;`, `Lcom/linkedin/android/realtime/api/model/RealTimeTopic;`. See the model inventory for field types.

<a id="aeaef29996220a2d"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/bionic/messaging/local/utils/TemplateSerializationUtils;-><clinit>()V
```


<a id="dc9989271bd419c3"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/bionic/messaging/repository/BionicMessagingMessageRepositoryImpl$saveMessages$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conversationUrn` | `toString(register:v13)` | Unknown |
| `mailboxUrn` | `toString(register:v13)` | Unknown |

Persisted queries: `voyagerMessagingDashMessengerConversations.65296535474ccd714fa5df07972b69a4`, `voyagerMessagingDashMessengerMessages.24570c83ba4719dcebf3daa0f2fe7960`.
Model declarations: `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation;`, `Lcom/linkedin/android/pegasus/gen/messenger/ConversationCursorMetadata;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message;`, `Lcom/linkedin/android/pegasus/gen/messenger/SyncMetadata;`, `Lcom/linkedin/bionic/messaging/local/room/models/BionicConversationData;`. See the model inventory for field types.

<a id="ebf4b3150c09dcb0"></a>

## mapError

DEX: `classes2.dex`. Return: `com.linkedin.android.architecture.data.Resource$Error`.

```text
Lcom/linkedin/bionic/messaging/utils/ResourceMapperExtensionKt;->mapError(Lcom/linkedin/android/graphqldatamanager/GraphQLResponse;)Lcom/linkedin/android/architecture/data/Resource$Error;
```
