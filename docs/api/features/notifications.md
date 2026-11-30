# notifications: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invoke](#e532a1d31e59a966) | arg0: java.lang.Object |  |
| [enableNotificationSetting](#b3a34cfdf0ee51fb) | arg0: com.linkedin.android.pegasus.gen.common.Urn |  |
| [handleNotificationsFeedbackInfo](#7fefe3fa880818d4) | arg0: com.linkedin.android.networking.LinkedInNetwork$1 | voyagerNotificationsDashFeedbackInfo.3a137da0af294828ed0a6a2b9914eec0 |
| [<init>](#89a7bb7b1f83e760) | arg0: com.linkedin.android.notifications.NotificationSettingsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: org.json.JSONObject |  |
| [<init>](#148cd5a442a35799) | arg0: com.linkedin.android.notifications.NotificationSettingsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#f74910bc518efac9) |  | NOTIFICATION_SETTINGS_DASH |
| [toggleTurnOff](#d0bb4c10bb46195e) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: boolean |  |
| [onViewCreated](#2a04633d1f6af8c2) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onViewCreated](#640799ba07919b83) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onSendMessageSuccess](#0cb2361e640c6a2a) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.Card, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.CardAction, arg2: com.linkedin.android.guide.GuideTrackingData, arg3: boolean |  |
| [updateCardInCache](#947943cb8c3d1872) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.Card, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.CardAction, arg2: boolean, arg3: boolean |  |
| [invoke](#d246b0fea00f6ba6) | arg0: java.lang.Object |  |
| [doSelectPill$default](#ef8036273b5ab748) | arg0: com.linkedin.android.notifications.NotificationsPillSwitchCoordinator, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.notifications.NotificationFilter, arg3: java.lang.String, arg4: int |  |
| [<init>](#42260f652477d725) | arg0: com.linkedin.android.groups.dash.entity.GroupsPromotionsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: int, arg4: com.linkedin.android.pegasus.gen.common.JsonModel, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#2187bb8fab326d73) | arg0: com.linkedin.android.notifications.NotificationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.notifications.NotificationsAggregateArgument, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [<init>](#25f61f3920b45d70) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: int, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#716c035b154be673) |  | GROUPS_DASH_GROUP_PROMOTIONS, voyagerIdentityDashProfiles.8f65bd0516953d1b934a2b45630ec099 |
| [<init>](#6727ceeafa68cb28) | arg0: com.linkedin.android.notifications.NotificationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.lang.String |  |
| [<init>](#426339c7a5a660b8) | arg0: com.linkedin.android.notifications.NotificationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#61dfd35639a3105f) |  | voyagerIdentityDashNotificationCards.1a420234bf744b98034f01940be93bb0, voyagerIdentityDashNotificationCards.2ea7fff13f676cfc05a0e30e2882d762 |
| [<init>](#75b1f3f15dd0722f) | arg0: com.linkedin.android.notifications.NotificationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#5356e62514713cec) |  | voyagerIdentityDashNotificationCards.2e624b4ff73657338e8df3e6a875c968, voyagerNotificationsDashFilterSheet.d5c155788998485b93a5201c4c6f6736 |
| [<init>](#932f5c45719f9e04) | arg0: com.linkedin.android.notifications.NotificationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [getDataManagerRequest](#05303084a11fda85) |  | NOTIFICATION_CARDS_DASH |
| [<init>](#36564b087241fd01) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.Card, arg3: int |  |
| [getDataManagerRequest](#8a00832e65945bca) |  |  |
| [cardsPagedList](#71f0db65628368f7) | arg0: com.linkedin.android.pegasus.gen.collection.CollectionTemplate, arg1: com.linkedin.android.infra.paging.PagedConfig, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchSingleCard](#ffc29c19f667b8a9) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [performAction](#274be58a4669f434) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String |  |
| [routeToTarget](#e177d86c57c0c22a) | arg0: android.content.Context, arg1: java.lang.String, arg2: java.lang.String |  |
| [run](#d8a9726e73a27b7c) |  |  |
| [clearBadgeCount](#720560540664ba69) | arg0: com.linkedin.android.l2m.badge.BadgeType, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance | JOBS_BADGING, MESSAGING_DASH_BADGING, NOTIFICATION_BADGING |
| [clearBadgedItem](#755b8aa787b174d2) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchBadges](#42f1b3c469804034) | arg0: boolean |  |
| [<init>](#f2c58fbf4e905614) | arg0: com.linkedin.android.pegasus.gen.common.JsonModel, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.notifications.badger.BadgerRepository, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#b07e47ed8a9ad595) |  | NOTIFICATION_BADGING |
| [access$400](#fe2b36df9f8fcc39) | arg0: com.linkedin.android.notifications.factories.NotificationSettingsFactory, arg1: int, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.Card, arg3: com.linkedin.android.infra.di.util.Reference, arg4: com.linkedin.android.notifications.NotificationSettingsFeature, arg5: com.linkedin.android.notifications.NotificationsFeature, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.setting.SettingOption, arg7: com.linkedin.android.notifications.NotificationSettingsFeature$DeletedCard | NOTIFICATION_EDGE_SETTING |
| [onClick](#699ebcf3a7ef6b25) | arg0: android.view.View |  |
| [<clinit>](#1255d399af1bb661) |  | voyagerIdentityDashEdgeSettings.ded7c622608df4826603acf5d0862113, voyagerIdentityDashNotificationCards.1a1ca07d1f7a6e1033fd88d5fd2da611, voyagerIdentityDashNotificationCards.1a420234bf744b98034f01940be93bb0, voyagerIdentityDashNotificationCards.2e624b4ff73657338e8df3e6a875c968, voyagerIdentityDashNotificationCards.2ea7fff13f676cfc05a0e30e2882d762, voyagerIdentityDashNotificationCards.9ac0b67ba15c4f502f0355d308dc4f3c, voyagerNotificationsDashBadgingItemCounts.81d96f91eeea995e1a65378cff471766, voyagerNotificationsDashBanner.15c012027f87b454c04f2345afea3fc6, voyagerNotificationsDashFeedbackInfo.3a137da0af294828ed0a6a2b9914eec0, voyagerNotificationsDashFilterSheet.d5c155788998485b93a5201c4c6f6736, voyagerNotificationsDashMultiSettingPrompt.37d8e9ad1af59746dc162d98d5530edb, voyagerNotificationsDashNotificationAcknowledgement.6da580075ad47af225d712f30f4407a5, voyagerNotificationsDashPushRegistration.0e3b610e9e5d9b7be357a08f12fb7d86, voyagerNotificationsDashPushRegistration.ea37e2f8a370c31385d12bf802b02ec5, voyagerNotificationsDashRateTheAppContext.26590a5dc8a3e87f595e33b980799233, voyagerNotificationsDashSettings.671196fac77372780dd4dc5646c57c8e, voyagerPropsDashPropsHomeCards.7385d82619846080cecdbee4402119f5 |
| [<init>](#a890407d7100fad8) |  |  |
| [acknowledgeDirectConnectNotification](#e07b61527c812e49) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.notifications.DirectConnectCallAction, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.notifications.MobileContextForInput | voyagerNotificationsDashNotificationAcknowledgement.6da580075ad47af225d712f30f4407a5 |
| [notificationsCardsByFilterVanityName](#a7d06b7bfb308d7e) | arg0: java.lang.Integer, arg1: java.lang.Integer, arg2: java.lang.String | voyagerIdentityDashNotificationCards.1a1ca07d1f7a6e1033fd88d5fd2da611 |
| [notificationsCardsWithFilter](#647646d507503e54) | arg0: java.lang.Integer, arg1: java.lang.Integer, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String | voyagerIdentityDashNotificationCards.a409092fb94875678794c4ac6dcddfd6 |
| [onCreate](#3ea0520f435501e7) | arg0: android.os.Bundle |  |
| [writeEdgeSettingToCache](#5d82f5f9d557baf5) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.edgesetting.EdgeSetting |  |
| [partialUpdateEdgeSetting](#ef2056da0173ab8a) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.edgesetting.EdgeSetting, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.edgesetting.EdgeSetting, arg2: com.linkedin.android.tracking.v2.event.PageInstance | NOTIFICATION_EDGE_SETTING |
| [getDataFromMessagingUri](#784571e00b18237d) | arg0: java.lang.String, arg1: java.lang.String |  |
| [<clinit>](#edeb61d0c7f1e372) |  |  |
| [buildNotification](#7c2d76aa62d1698e) | arg0: com.linkedin.android.notifications.push.PushViewData |  |
| [toggleLiveTokenRegistration](#22033afea172ddbf) | arg0: boolean, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [toggleRegistration](#8a83884b078a294a) | arg0: boolean, arg1: boolean, arg2: java.lang.String, arg3: boolean | PUSH_REGISTRATION |
| [getMediaType](#d156da1ff8a65788) | arg0: int |  |
| [m](#afb6aed73847904e) | arg0: com.linkedin.android.marketplaces.graphql.MarketplacesGraphQLClient, arg1: java.lang.String, arg2: java.lang.String |  |
| [m](#fd906adccaf960a7) | arg0: com.linkedin.android.premium.graphql.PremiumGraphQLClient, arg1: java.lang.String, arg2: java.lang.String |  |
| [name$4](#a797c865a42f080c) | arg0: int |  |
| [acknowledgeDirectConnect](#a1ee40bc1b1a483d) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.notifications.DirectConnectCallAction, arg4: java.lang.String |  |
| [<clinit>](#83f7518c02bbb12e) |  |  |
| [getDataBinder](#f244becb496c863e) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#8da44e8d3fda8652) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |

<a id="e532a1d31e59a966"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/notifications/AsyncMappedPagedList$observer$1$doOnMain$1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/media/pages/autocaptions/AutoCaptionsEditTranscriptLineViewData;`, `Lcom/linkedin/android/news/rundown/RundownAggregateResponse;`, `Lcom/linkedin/android/news/storyline/StorylineCarouselAggregateResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageUpsertResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Rundown;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Storyline;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/TranscriptLine;`. See the model inventory for field types.

<a id="b3a34cfdf0ee51fb"></a>

## enableNotificationSetting

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/notifications/NotificationSettingsFeature;->enableNotificationSetting(Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/LiveData;
```


<a id="7fefe3fa880818d4"></a>

## handleNotificationsFeedbackInfo

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationSettingsFeature;->handleNotificationsFeedbackInfo(Lcom/linkedin/android/networking/LinkedInNetwork$1;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `notificationTypeUrn` | `toString(field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/setting/SettingOption;->notificationTypeUrn Lcom/linkedin/android/pegasus/gen/common/Urn;)` | Unknown |

Persisted queries: `voyagerNotificationsDashFeedbackInfo.3a137da0af294828ed0a6a2b9914eec0`.
Response fields: `notificationsDashFeedbackInfoByNotificationType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/setting/SettingOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationsFeedbackInfo;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="89a7bb7b1f83e760"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationSettingsRepository$1;-><init>(Lcom/linkedin/android/notifications/NotificationSettingsRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/json/JSONObject;)V
```


<a id="148cd5a442a35799"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationSettingsRepository$1;-><init>(Lcom/linkedin/android/notifications/NotificationSettingsRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f74910bc518efac9"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/notifications/NotificationSettingsRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `NOTIFICATION_SETTINGS_DASH`.
Model declarations: `Lcom/linkedin/android/notifications/NotificationSettingsRepository$1;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="d0bb4c10bb46195e"></a>

## toggleTurnOff

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/notifications/NotificationSettingsRepository;->toggleTurnOff(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Z)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationSetting$Builder;`. See the model inventory for field types.

<a id="2a04633d1f6af8c2"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsAggregateFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="640799ba07919b83"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsDeprecatedAggregateFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="0cb2361e640c6a2a"></a>

## onSendMessageSuccess

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsFeature;->onSendMessageSuccess(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;Lcom/linkedin/android/guide/GuideTrackingData;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;`. See the model inventory for field types.

<a id="947943cb8c3d1872"></a>

## updateCardInCache

DEX: `classes5.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/notifications/NotificationsFeature;->updateCardInCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;ZZ)Landroidx/lifecycle/MutableLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardActionType;`. See the model inventory for field types.

<a id="d246b0fea00f6ba6"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/notifications/NotificationsMultiSettingFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/notifications/NotificationsMultiSettingFeature$FetchMultiSettingPromptArgument;`. See the model inventory for field types.

<a id="ef8036273b5ab748"></a>

## doSelectPill$default

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsPillSwitchCoordinator;->doSelectPill$default(Lcom/linkedin/android/notifications/NotificationsPillSwitchCoordinator;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter;Ljava/lang/String;I)V
```

Model declarations: `Lcom/linkedin/android/notifications/CardsWrapper;`, `Lcom/linkedin/android/notifications/NotificationsConstants;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPill;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="42260f652477d725"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$1;-><init>(Lcom/linkedin/android/groups/dash/entity/GroupsPromotionsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;ILcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="2187bb8fab326d73"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$1;-><init>(Lcom/linkedin/android/notifications/NotificationsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/notifications/NotificationsAggregateArgument;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="25f61f3920b45d70"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$1;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;ILcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="716c035b154be673"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `toString(register:v4)` | Unknown |

Central routes: `GROUPS_DASH_GROUP_PROMOTIONS`.
Persisted queries: `voyagerIdentityDashProfiles.8f65bd0516953d1b934a2b45630ec099`.
Response fields: `identityDashProfilesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`. See the model inventory for field types.

<a id="6727ceeafa68cb28"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$2;-><init>(Lcom/linkedin/android/notifications/NotificationsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="426339c7a5a660b8"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$2;-><init>(Lcom/linkedin/android/notifications/NotificationsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="61dfd35639a3105f"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `cardIds` | `singletonList(register:v3)` | Unknown |
| `notificationType` | `createPageInstanceHeader(register:v2)` | Unknown |
| `groupBy` | `singleton(field:Lcom/linkedin/android/notifications/NotificationsPemMetadata;->NOTIFICATIONS_FETCH_SINGLE_CARD_GRAPHQL Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)` | Unknown |

Persisted queries: `voyagerIdentityDashNotificationCards.1a420234bf744b98034f01940be93bb0`, `voyagerIdentityDashNotificationCards.2ea7fff13f676cfc05a0e30e2882d762`.
Response fields: `identityDashNotificationCardsBySecondaryCards`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/SecondaryNotificationsMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="75b1f3f15dd0722f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$3;-><init>(Lcom/linkedin/android/notifications/NotificationsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="5356e62514713cec"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `selectedFilterUrn` | `register:v3` | Unknown |
| `notificationCardUrn` | `field:Lcom/linkedin/restli/common/EmptyRecord;->BUILDER Lcom/linkedin/restli/common/EmptyRecordBuilder;` | Unknown |
| `start` | `valueOf(0)` | Unknown |
| `count` | `valueOf(20)` | Unknown |

Persisted queries: `voyagerIdentityDashNotificationCards.2e624b4ff73657338e8df3e6a875c968`, `voyagerNotificationsDashFilterSheet.d5c155788998485b93a5201c4c6f6736`.
Response fields: `identityDashNotificationCardsByAggregatedCards`, `notificationsDashFilterSheetByFilter`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilterSheet;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="932f5c45719f9e04"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$6;-><init>(Lcom/linkedin/android/notifications/NotificationsRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="05303084a11fda85"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$6;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `NOTIFICATION_CARDS_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="36564b087241fd01"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$9;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;I)V
```


<a id="8a00832e65945bca"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository$9;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/notifications/NotificationsRepository$9;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`. See the model inventory for field types.

<a id="71f0db65628368f7"></a>

## cardsPagedList

DEX: `classes5.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository;->cardsPagedList(Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;Lcom/linkedin/android/infra/paging/PagedConfig;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/MediatorLiveData;
```


<a id="ffc29c19f667b8a9"></a>

## fetchSingleCard

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository;->fetchSingleCard(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="274be58a4669f434"></a>

## performAction

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/notifications/NotificationsRepository;->performAction(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="e177d86c57c0c22a"></a>

## routeToTarget

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/NotificationsRouter;->routeToTarget(Landroid/content/Context;Ljava/lang/String;Ljava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `/learning-app`, `/premium/premium-perks`, `https://play.google.com/store/paymentmethods`.

<a id="d8a9726e73a27b7c"></a>

## run

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/SafeSerialExecutor$$ExternalSyntheticLambda0;->run()V
```

Model declarations: `Lcom/linkedin/android/notifications/push/LivePushViewData;`. See the model inventory for field types.

<a id="720560540664ba69"></a>

## clearBadgeCount

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/badger/BadgerImpl;->clearBadgeCount(Lcom/linkedin/android/l2m/badge/BadgeType;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Central routes: `JOBS_BADGING`, `MESSAGING_DASH_BADGING`, `NOTIFICATION_BADGING`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="755b8aa787b174d2"></a>

## clearBadgedItem

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/badger/BadgerImpl;->clearBadgedItem(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="42f1b3c469804034"></a>

## fetchBadges

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/notifications/badger/BadgerImpl;->fetchBadges(Z)Landroidx/lifecycle/LiveData;
```


<a id="f2c58fbf4e905614"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/badger/BadgerRepository$clearBadgedItem$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/notifications/badger/BadgerRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="b07e47ed8a9ad595"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/notifications/badger/BadgerRepository$clearBadgedItem$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `NOTIFICATION_BADGING`.
Model declarations: `Lcom/linkedin/android/notifications/badger/BadgerRepository$clearBadgedItem$1;`. See the model inventory for field types.

<a id="fe2b36df9f8fcc39"></a>

## access$400

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/factories/NotificationSettingsFactory;->access$400(Lcom/linkedin/android/notifications/factories/NotificationSettingsFactory;ILcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/notifications/NotificationSettingsFeature;Lcom/linkedin/android/notifications/NotificationsFeature;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/setting/SettingOption;Lcom/linkedin/android/notifications/NotificationSettingsFeature$DeletedCard;)V
```

Central routes: `NOTIFICATION_EDGE_SETTING`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/setting/SettingOption;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/mypreferences/m/notification-channels/on-linkedin`.

<a id="699ebcf3a7ef6b25"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/factories/NotificationsFactory$5;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/notifications/factories/NotificationsFactory$5;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/`, `/voyager/api/`.

<a id="1255d399af1bb661"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/graphql/NotificationsGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerIdentityDashEdgeSettings.ded7c622608df4826603acf5d0862113`, `voyagerIdentityDashNotificationCards.1a1ca07d1f7a6e1033fd88d5fd2da611`, `voyagerIdentityDashNotificationCards.1a420234bf744b98034f01940be93bb0`, `voyagerIdentityDashNotificationCards.2e624b4ff73657338e8df3e6a875c968`, `voyagerIdentityDashNotificationCards.2ea7fff13f676cfc05a0e30e2882d762`, `voyagerIdentityDashNotificationCards.9ac0b67ba15c4f502f0355d308dc4f3c`, `voyagerNotificationsDashBadgingItemCounts.81d96f91eeea995e1a65378cff471766`, `voyagerNotificationsDashBanner.15c012027f87b454c04f2345afea3fc6`, `voyagerNotificationsDashFeedbackInfo.3a137da0af294828ed0a6a2b9914eec0`, `voyagerNotificationsDashFilterSheet.d5c155788998485b93a5201c4c6f6736`, `voyagerNotificationsDashMultiSettingPrompt.37d8e9ad1af59746dc162d98d5530edb`, `voyagerNotificationsDashNotificationAcknowledgement.6da580075ad47af225d712f30f4407a5`, `voyagerNotificationsDashPushRegistration.0e3b610e9e5d9b7be357a08f12fb7d86`, `voyagerNotificationsDashPushRegistration.ea37e2f8a370c31385d12bf802b02ec5`, `voyagerNotificationsDashRateTheAppContext.26590a5dc8a3e87f595e33b980799233`, `voyagerNotificationsDashSettings.671196fac77372780dd4dc5646c57c8e`, `voyagerPropsDashPropsHomeCards.7385d82619846080cecdbee4402119f5`.

<a id="a890407d7100fad8"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/graphql/NotificationsGraphQLClient;-><init>()V
```


<a id="e07b61527c812e49"></a>

## acknowledgeDirectConnectNotification

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/notifications/graphql/NotificationsGraphQLClient;->acknowledgeDirectConnectNotification(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/DirectConnectCallAction;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/MobileContextForInput;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `candidateUrn` | `parameter:arg0` | Unknown |
| `conferenceUrn` | `parameter:arg1` | Unknown |
| `recruiterUrn` | `parameter:arg2` | Unknown |
| `action` | `parameter:arg3` | Unknown |
| `reason` | `register:v7` | Unknown |
| `mobileContext` | `register:v8` | Unknown |

Persisted queries: `voyagerNotificationsDashNotificationAcknowledgement.6da580075ad47af225d712f30f4407a5`.
Response fields: `doAcknowledgeDirectConnectNotificationsDashNotificationAcknowledgement`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="a7d06b7bfb308d7e"></a>

## notificationsCardsByFilterVanityName

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/notifications/graphql/NotificationsGraphQLClient;->notificationsCardsByFilterVanityName(Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `start` | `parameter:arg0` | Unknown |
| `count` | `parameter:arg1` | Unknown |
| `filterVanityName` | `register:v5` | Unknown |

Persisted queries: `voyagerIdentityDashNotificationCards.1a1ca07d1f7a6e1033fd88d5fd2da611`.
Response fields: `identityDashNotificationCardsByFilterVanityName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="647646d507503e54"></a>

## notificationsCardsWithFilter

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/notifications/graphql/NotificationsGraphQLClient;->notificationsCardsWithFilter(Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `start` | `parameter:arg0` | Unknown |
| `count` | `parameter:arg1` | Unknown |
| `filterUrn` | `register:v5` | Unknown |
| `paginationToken` | `register:v6` | Unknown |
| `paginationCursor` | `register:v7` | Unknown |

Persisted queries: `voyagerIdentityDashNotificationCards.a409092fb94875678794c4ac6dcddfd6`.
Response fields: `identityDashNotificationCardsByNotifications`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3ea0520f435501e7"></a>

## onCreate

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/optin/EdgeSettingsBottomSheetDialogFragment;->onCreate(Landroid/os/Bundle;)V
```


<a id="5d82f5f9d557baf5"></a>

## writeEdgeSettingToCache

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/optin/EdgeSettingsFeature;->writeEdgeSettingToCache(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;)V
```


<a id="ef2056da0173ab8a"></a>

## partialUpdateEdgeSetting

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/notifications/optin/EdgeSettingsRepository;->partialUpdateEdgeSetting(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Central routes: `NOTIFICATION_EDGE_SETTING`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`. See the model inventory for field types.

<a id="784571e00b18237d"></a>

## getDataFromMessagingUri

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/notifications/push/MessagingPushDeeplinkHelperImpl;->getDataFromMessagingUri(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;
```


<a id="edeb61d0c7f1e372"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/push/MessagingPushDeeplinkHelperImplKt;-><clinit>()V
```


<a id="7c2d76aa62d1698e"></a>

## buildNotification

DEX: `classes5.dex`. Return: `androidx.core.app.NotificationCompat$Builder`.

```text
Lcom/linkedin/android/notifications/push/NotificationBuilderImpl;->buildNotification(Lcom/linkedin/android/notifications/push/PushViewData;)Landroidx/core/app/NotificationCompat$Builder;
```

Model declarations: `Lcom/linkedin/android/notifications/push/PushViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/store/paymentmethods`, `https://www.linkedin.com/recruiter`.

<a id="22033afea172ddbf"></a>

## toggleLiveTokenRegistration

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/notifications/push/NotificationsPushRegistrationRepository;->toggleLiveTokenRegistration(ZLjava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="8a83884b078a294a"></a>

## toggleRegistration

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/notifications/push/NotificationsPushRegistrationRepository;->toggleRegistration(ZZLjava/lang/String;Z)Landroidx/lifecycle/LiveData;
```

Central routes: `PUSH_REGISTRATION`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="d156da1ff8a65788"></a>

## getMediaType

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/notifications/push/Push$$ExternalSyntheticOutline1;->getMediaType(I)Ljava/lang/String;
```


<a id="afb6aed73847904e"></a>

## m

DEX: `classes4.dex`. Return: `com.linkedin.graphql.client.Query`.

```text
Lcom/linkedin/android/notifications/push/Push$$ExternalSyntheticOutline1;->m(Lcom/linkedin/android/marketplaces/graphql/MarketplacesGraphQLClient;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/graphql/client/Query;
```


<a id="fd906adccaf960a7"></a>

## m

DEX: `classes4.dex`. Return: `com.linkedin.graphql.client.Query`.

```text
Lcom/linkedin/android/notifications/push/Push$$ExternalSyntheticOutline1;->m(Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/graphql/client/Query;
```


<a id="a797c865a42f080c"></a>

## name$4

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/notifications/push/Push$$ExternalSyntheticOutline1;->name$4(I)Ljava/lang/String;
```


<a id="a1ee40bc1b1a483d"></a>

## acknowledgeDirectConnect

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/push/PushFeatureImpl;->acknowledgeDirectConnect(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/DirectConnectCallAction;Ljava/lang/String;)V
```


<a id="83f7518c02bbb12e"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/notifications/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="f244becb496c863e"></a>

## getDataBinder

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/notifications/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="8da44e8d3fda8652"></a>

## getDataBinder

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/notifications/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
