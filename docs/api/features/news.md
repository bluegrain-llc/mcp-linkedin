# news: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [m](#5c6eb52920f4048d) | arg0: com.linkedin.android.messenger.data.graphql.MessengerGraphQLClient, arg1: java.lang.String, arg2: java.lang.String |  |
| [m](#3b92df99722a0e90) | arg0: com.linkedin.android.pages.graphql.PagesGraphQLClient, arg1: java.lang.String, arg2: java.lang.String |  |
| [onChanged](#e12312c24578f8e4) | arg0: java.lang.Object |  |
| [<init>](#2d3687244b2fc90f) | arg0: com.linkedin.android.news.rundown.RundownRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String | voyagerNewsDashRundowns.04ac07b93590739ff50941527766dc75, voyagerNewsDashRundowns.2a9454bd9fc252dd68499b06b79e0aa8, voyagerNewsDashRundowns.adfe8e72b9c281827d4438b73d160f40, voyagerNewsDashRundowns.d0ad7b5780ae941d7105a30457489796 |
| [getAggregateRequestBuilder](#c875e209c103ce00) |  |  |
| [parseAggregateResponse](#7594d3ee3b43833c) | arg0: java.util.Map |  |
| [invoke$com$linkedin$android$messaging$repo$MessagingPrefillRepository$$ExternalSyntheticLambda0](#a891324f8385755e) |  | voyagerMessagingDashMessagePrefill.33ff2c8c2be6174aee199fb1304d8787 |
| [invoke$com$linkedin$android$messaging$repo$circles$MessagingCirclesRepository$$ExternalSyntheticLambda2](#7ec512385345bac5) |  | voyagerMessagingDashCircleInvitations.ee1104ff4e8ab194bf06bf8cfe79bb59 |
| [invoke$com$linkedin$android$messaging$sponsored$SponsoredMessagingRepository$$ExternalSyntheticLambda0](#98ad008f43bf99c4) |  | voyagerMessagingDashSponsoredMessagingBanner.dac5704ad0c866c6c43de8b315caff28 |
| [invoke$com$linkedin$android$messenger$data$repository$MessengerFactoryImpl$$ExternalSyntheticLambda0](#608b55ba38f18428) |  |  |
| [invoke$com$linkedin$android$networking$grpc$transport$GrpcNetworkClient$$ExternalSyntheticLambda6](#caca0dfcb7df394a) |  |  |
| [createStorylineUpdatesByUrnGraphQLClient](#8c09c48b489ef2a7) | arg0: java.lang.String, arg1: int, arg2: int, arg3: java.lang.String | voyagerFeedDashInterestUpdates.4439574e8701d314dc7da0e9eda979b7 |
| [fetchSingleStoryline](#f233795b2d76f260) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [inflateContainer](#70f680ffc27375e6) | arg0: android.view.View, arg1: android.view.LayoutInflater |  |
| [onBind](#66ced9e346adccf7) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [<clinit>](#d115c248dced15d7) |  |  |
| [getDataBinder](#772efee9aed5dac0) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="5c6eb52920f4048d"></a>

## m

DEX: `classes2.dex`. Return: `com.linkedin.graphql.client.Query`.

```text
Lcom/linkedin/android/news/StorylineType$EnumUnboxingLocalUtility;->m(Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/graphql/client/Query;
```


<a id="3b92df99722a0e90"></a>

## m

DEX: `classes2.dex`. Return: `com.linkedin.graphql.client.Query`.

```text
Lcom/linkedin/android/news/StorylineType$EnumUnboxingLocalUtility;->m(Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/graphql/client/Query;
```


<a id="e12312c24578f8e4"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/news/rundown/RundownFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/AllRelevantAndSummaryInvitationsResponse;`, `Lcom/linkedin/android/notifications/optin/EdgeSettingsFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSettingOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Storyline;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/me/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/notifications/MyNetworkNotification$Notification;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/notifications/MyNetworkNotification;`. See the model inventory for field types.

<a id="2d3687244b2fc90f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/news/rundown/RundownRepository$fetchRundown$1;-><init>(Lcom/linkedin/android/news/rundown/RundownRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```

Persisted queries: `voyagerNewsDashRundowns.04ac07b93590739ff50941527766dc75`, `voyagerNewsDashRundowns.2a9454bd9fc252dd68499b06b79e0aa8`, `voyagerNewsDashRundowns.adfe8e72b9c281827d4438b73d160f40`, `voyagerNewsDashRundowns.d0ad7b5780ae941d7105a30457489796`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Rundown;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c875e209c103ce00"></a>

## getAggregateRequestBuilder

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/news/rundown/RundownRepository$fetchRundown$1;->getAggregateRequestBuilder()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```


<a id="7594d3ee3b43833c"></a>

## parseAggregateResponse

DEX: `classes5.dex`. Return: `com.linkedin.android.infra.AggregateResponse`.

```text
Lcom/linkedin/android/news/rundown/RundownRepository$fetchRundown$1;->parseAggregateResponse(Ljava/util/Map;)Lcom/linkedin/android/infra/AggregateResponse;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="a891324f8385755e"></a>

## invoke$com$linkedin$android$messaging$repo$MessagingPrefillRepository$$ExternalSyntheticLambda0

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/news/rundown/RundownScreenKt$$ExternalSyntheticLambda4;->invoke$com$linkedin$android$messaging$repo$MessagingPrefillRepository$$ExternalSyntheticLambda0()Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `recipients` | `field:Lcom/linkedin/android/news/rundown/RundownScreenKt$$ExternalSyntheticLambda4;->f$1 Ljava/lang/Object;` | Unknown |

Persisted queries: `voyagerMessagingDashMessagePrefill.33ff2c8c2be6174aee199fb1304d8787`.
Response fields: `messagingDashMessagePrefillByPrefillByRecipientContext`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagePrefill;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="7ec512385345bac5"></a>

## invoke$com$linkedin$android$messaging$repo$circles$MessagingCirclesRepository$$ExternalSyntheticLambda2

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/news/rundown/RundownScreenKt$$ExternalSyntheticLambda4;->invoke$com$linkedin$android$messaging$repo$circles$MessagingCirclesRepository$$ExternalSyntheticLambda2()Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `field:Lcom/linkedin/android/news/rundown/RundownScreenKt$$ExternalSyntheticLambda4;->f$1 Ljava/lang/Object;` | Unknown |

Persisted queries: `voyagerMessagingDashCircleInvitations.ee1104ff4e8ab194bf06bf8cfe79bb59`.
Response fields: `updateMessagingDashCircleInvitations`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="98ad008f43bf99c4"></a>

## invoke$com$linkedin$android$messaging$sponsored$SponsoredMessagingRepository$$ExternalSyntheticLambda0

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/news/rundown/RundownScreenKt$$ExternalSyntheticLambda4;->invoke$com$linkedin$android$messaging$sponsored$SponsoredMessagingRepository$$ExternalSyntheticLambda0()Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `previousCreativeUrn` | `register:v3` | Unknown |

Persisted queries: `voyagerMessagingDashSponsoredMessagingBanner.dac5704ad0c866c6c43de8b315caff28`.
Response fields: `messagingDashSponsoredMessagingBannerByBannerRecommendation`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/SponsoredMessageBannerRenderComponent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="608b55ba38f18428"></a>

## invoke$com$linkedin$android$messenger$data$repository$MessengerFactoryImpl$$ExternalSyntheticLambda0

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/news/rundown/RundownScreenKt$$ExternalSyntheticLambda4;->invoke$com$linkedin$android$messenger$data$repository$MessengerFactoryImpl$$ExternalSyntheticLambda0()Ljava/lang/Object;
```


<a id="caca0dfcb7df394a"></a>

## invoke$com$linkedin$android$networking$grpc$transport$GrpcNetworkClient$$ExternalSyntheticLambda6

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/news/rundown/RundownScreenKt$$ExternalSyntheticLambda4;->invoke$com$linkedin$android$networking$grpc$transport$GrpcNetworkClient$$ExternalSyntheticLambda6()Ljava/lang/Object;
```


<a id="8c09c48b489ef2a7"></a>

## createStorylineUpdatesByUrnGraphQLClient

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/news/storyline/StorylineRepository;->createStorylineUpdatesByUrnGraphQLClient(Ljava/lang/String;IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `urn` | `parameter:arg0` | Unknown |
| `count` | `valueOf(parameter:arg1)` | Unknown |
| `start` | `valueOf(parameter:arg2)` | Unknown |
| `moduleKey` | `storyline-feed:phone` | Unknown |
| `paginationToken` | `register:v6` | Unknown |

Persisted queries: `voyagerFeedDashInterestUpdates.4439574e8701d314dc7da0e9eda979b7`.
Response fields: `feedDashInterestUpdatesByInterestFeedByUrn`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="f233795b2d76f260"></a>

## fetchSingleStoryline

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/news/storyline/StorylineRepository;->fetchSingleStoryline(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="70f680ffc27375e6"></a>

## inflateContainer

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/news/storyline/StorylineShareBottomSheetFragment;->inflateContainer(Landroid/view/View;Landroid/view/LayoutInflater;)V
```


<a id="66ced9e346adccf7"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/news/storyline/StorylineSummaryInfoBottomSheetPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/72665`.

<a id="d115c248dced15d7"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/news/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="772efee9aed5dac0"></a>

## getDataBinder

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/news/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
