# groups: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [writeModelToCache](#6264aa0a69e7a1fa) | arg0: com.linkedin.android.pegasus.gen.collection.CollectionTemplate, arg1: java.lang.String |  |
| [invoke](#725147a063f9ceaa) |  |  |
| [onLoadWithArgument](#bde6cd73bdf287fa) | arg0: java.lang.Object |  |
| [sendGroupCreationRequest](#3acd03083752adc2) |  | GROUPS_DASH |
| [sendGroupEditRequest](#449ece473ce1f71d) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.Group |  |
| [access$000](#20fcbb4a09225eed) | arg0: com.linkedin.android.groups.dash.bottomsheet.GroupsDashBottomSheetCreatorHelper, arg1: com.linkedin.android.pegasus.gen.common.Urn | LAUNCH_ALERT |
| [invoke](#814a9b8459c51a22) |  |  |
| [onViewCreated](#f0b36135e9ee5f39) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#b6c89d0dcbfe102b) | arg0: com.linkedin.android.groups.dash.entity.GroupsDashRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#78bfd8d9112dc7be) |  | voyagerGroupsDashPostRecommendation.74f44911c6834edf9d96342b4b2e9a26, voyagerGroupsDashPostRecommendation.d0e9f810d464a9f09f67e78cc76aab3c |
| [<init>](#6a9f1a8f82b32e9d) | arg0: com.linkedin.android.groups.dash.entity.GroupsDashRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: boolean, arg7: boolean, arg8: org.json.JSONObject, arg9: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#d121ef8698f46e11) |  | GROUPS_DASH |
| [fetchGroup](#3034e5635a67e453) | arg0: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String, arg3: boolean |  |
| [fetchGroupFromCache](#22f00f34750f5d6d) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [saveGroupToCache](#b20e7d21318db989) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.Group, arg1: com.linkedin.android.pegasus.gen.common.Urn |  |
| [onMembershipUpdateResponse](#b700bfa3683aee80) | arg0: com.linkedin.android.architecture.data.Resource, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.GroupMembershipActionType, arg2: com.linkedin.android.pegasus.gen.common.Urn |  |
| [pinGroupPostAction](#127ae1f15561ee07) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: boolean |  |
| [onChanged](#3756f659fffff7c3) | arg0: java.lang.Object |  |
| [getGraphQLRequestBuilder](#0f3e661d04a890b4) | arg0: int, arg1: int, arg2: java.lang.String | voyagerFeedDashGroupsUpdates.28d96517e0d809a431e2bff34823a3b8, voyagerFeedDashGroupsUpdates.b376d43831371ab1ea0aa4cb882242e8, voyagerFeedDashGroupsUpdates.b8871f1643a38e2adb9203187d7db830 |
| [setPromotionsViewData](#76f1319a2eb8467f) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.Group, arg1: boolean |  |
| [markGroupPromotionAction](#81ea58be9224c393) | arg0: int, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#12aa72a3c07b312f) | arg0: com.linkedin.android.groups.dash.entity.autoapproval.GroupsSelectApprovalCriteriaPresenter, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder[] |  |
| [getDashUpdateGraphQLRequestBuilder](#378de2173ca774d4) | arg0: int, arg1: int | voyagerFeedDashGroupsUpdates.2d3a4c804df5fe8e040a5b04106f7974, voyagerFeedDashGroupsUpdates.64814e71e0420df410a5d7b0932db2cf, voyagerFeedDashGroupsUpdates.aac65dcb42a18c3d20407965ec7a3e61, voyagerFeedDashGroupsUpdates.b6ca9aa41ae018b49ed70a111030eaf3 |
| [submitPostNetworkCall](#6e0415d311195d11) | arg0: org.json.JSONObject, arg1: android.net.Uri, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [updatePostRecommendationAction](#f6536cc75d8fb127) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.PostRecommendationPerformedAction, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.RecommendationUseCase, arg5: com.linkedin.android.tracking.v2.event.PageInstance | GROUPS_RECOMMENDATIONS |
| [updateGroupMemberships](#45eff6eab0ee4884) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.GroupMembershipActionType, arg1: com.linkedin.android.pegasus.gen.common.Urn |  |
| [getRequestForPage](#f170f64b008b6581) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerGroupsDashGroupMemberships.19a443fe899b9031f415a8eeed270612, voyagerGroupsDashGroupMemberships.9ad3b8e397890308f8ada31a47a96363 |
| [getRequestForPage](#cb10287325ac60e7) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerGroupsDashGroupMemberships.5ff0d89b527103307985d162b13a6f3d |
| [fetchGroupAdminSettings](#e2eb918cb91d3baa) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: boolean |  |
| [fetchMembersList](#1f1fca3bd0bc32a0) | arg0: java.lang.String, arg1: int, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.paging.PagedConfig |  |
| [updateSingleGroupMembershipStatus](#9756bf20a37e68a0) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.GroupMembershipActionType, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#5854b4f70ff9f931) | arg0: com.linkedin.android.groups.dash.pinpost.GroupsPinPostRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: boolean, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#8891f1fd9cbf69f9) | arg0: com.linkedin.android.growth.onboarding.OnboardingDashRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: java.util.ArrayList, arg4: boolean, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9d3d98624453b385) | arg0: com.linkedin.android.notifications.multisetting.NotificationsMultiSettingRepository, arg1: java.lang.String, arg2: boolean, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#7f1125b72209a847) | arg0: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg1: boolean, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#96b12509b60ace4d) |  | voyagerGroupsDashGroupPostPinsV2.8fe3e3b2135049cb1a8541653cd2f869, voyagerGroupsDashGroupPostPinsV2.d9bed0c757807c2edd3a1cc0a68e97c8, voyagerJobsDashOpenToWorkPreferencesFormElementInput.93c58be594582d2c039b3fa6dc0448ab, voyagerOrganizationDashProductUsageSurveys.ac818b513b3ea888b81ffa08e83c2ed9, voyagerPropsDashPropsHomeCards.7385d82619846080cecdbee4402119f5 |
| [getDataManagerRequest](#73c742e0210e4633) |  | FEED_DASH_SAVE_STATES, voyagerJobsDashSkillAssessmentCards.a687b441ad87caa019a5e023f4af126b |
| [getRequestForPage](#4848ef19274485e6) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate, arg3: com.linkedin.android.liauthlib.sso.LiSSOHelper$1 |  |
| [<clinit>](#b090e9541558f4b8) |  | voyagerFeedDashGroupsUpdates.28d96517e0d809a431e2bff34823a3b8, voyagerFeedDashGroupsUpdates.2d3a4c804df5fe8e040a5b04106f7974, voyagerFeedDashGroupsUpdates.64814e71e0420df410a5d7b0932db2cf, voyagerFeedDashGroupsUpdates.aac65dcb42a18c3d20407965ec7a3e61, voyagerFeedDashGroupsUpdates.b376d43831371ab1ea0aa4cb882242e8, voyagerFeedDashGroupsUpdates.b6ca9aa41ae018b49ed70a111030eaf3, voyagerFeedDashGroupsUpdates.b8871f1643a38e2adb9203187d7db830, voyagerGroupsDashGroupAdminSettings.4df6d7054e056304e40a552864a9fbed, voyagerGroupsDashGroupAdminSettings.8a7c5490658cb3b99194b10e28d1b6d5, voyagerGroupsDashGroupInsights.df0c5704a18baa6ff19ffdf353ee2ace, voyagerGroupsDashGroupMemberships.19a443fe899b9031f415a8eeed270612, voyagerGroupsDashGroupMemberships.51b95b774f55b38d89b7342f0b7c6041, voyagerGroupsDashGroupMemberships.5ff0d89b527103307985d162b13a6f3d, voyagerGroupsDashGroupMemberships.dd5bd8ba21708b057103c8abe03c1f54, voyagerGroupsDashGroupMemberships.ebc5bcbf5bdd51197e0360183bf8a36d, voyagerGroupsDashGroupPostPinsV2.0255ce7292f5e3983a838bebe3e06411, voyagerGroupsDashGroupPostPinsV2.8fe3e3b2135049cb1a8541653cd2f869, voyagerGroupsDashGroupPostPinsV2.d9bed0c757807c2edd3a1cc0a68e97c8, voyagerGroupsDashGroupPromotions.a13ac421fe9489156dfa0eefc9ee0a32, voyagerGroupsDashGroups.65aec64d9bc8a2e2a28d72b3ba479582, voyagerGroupsDashGroups.87aec9e233ac83bb6d7426598f798795, voyagerGroupsDashGroups.d8bb3b13d0fbf6ba4a663c29da58a3a9, voyagerGroupsDashGroups.f9947d514a15d572e8f9140575b1dc4c, voyagerGroupsDashGroupsPlus.df4a4b3c4233bb9f9f532e4313416434, voyagerGroupsDashPostRecommendation.74f44911c6834edf9d96342b4b2e9a26, voyagerGroupsDashPostRecommendation.d0e9f810d464a9f09f67e78cc76aab3c |
| [<init>](#8a10481cdb9b1d43) |  |  |
| [groupsById](#6bd02f2b91988ff4) | arg0: java.lang.String | voyagerGroupsDashGroups.87aec9e233ac83bb6d7426598f798795 |
| [onClick](#8e292af32e877d30) | arg0: android.view.View |  |
| [onLoadWithArgument](#f2067945b06a6f00) | arg0: java.lang.Object |  |
| [getRequest](#2e5ae35c178b03c6) | arg0: java.lang.String | voyagerGroupsDashGroupMemberships.dd5bd8ba21708b057103c8abe03c1f54 |
| [onClick](#b859d131bf6bc97f) | arg0: android.view.View |  |
| [<init>](#657f971320daa9b2) | arg0: android.content.Context, arg1: com.linkedin.android.infra.webviewer.WebRouterUtil, arg2: com.linkedin.android.litrackinglib.metric.Tracker, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder[] |  |
| [onClick](#d72caf37b5e97a92) | arg0: android.view.View |  |
| [getErrorMessage](#d82853106daf6319) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.Throwable, arg2: java.lang.String |  |
| [<clinit>](#d52ca851e218fcea) |  |  |
| [getDataBinder](#09c951eaae4de304) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="6264aa0a69e7a1fa"></a>

## writeModelToCache

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/GroupsRepositoryUtils;->writeModelToCache(Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;Ljava/lang/String;)V
```


<a id="725147a063f9ceaa"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/groups/create/GroupsDashFormSettingsSegmentPresenter$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a540601`.

<a id="bde6cd73bdf287fa"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/groups/create/GroupsFormFeature$2;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/careers/opentojobs/OpenToJobsFeature;`, `Lcom/linkedin/android/conversations/comments/CommentsBottomSheetViewModel$CommentStartersFetchArg;`, `Lcom/linkedin/android/conversations/socialdetail/SocialDetailArgument;`, `Lcom/linkedin/android/conversations/votesdetail/VotesDetailArgument;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantAutoRateGoodFitFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/jobdetails/CardSectionType;`. See the model inventory for field types.

<a id="3acd03083752adc2"></a>

## sendGroupCreationRequest

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/create/GroupsFormFeature;->sendGroupCreationRequest()V
```

Central routes: `GROUPS_DASH`.
Model declarations: `Lcom/linkedin/android/groups/create/GroupsFormFeature;`. See the model inventory for field types.

<a id="449ece473ce1f71d"></a>

## sendGroupEditRequest

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/create/GroupsFormFeature;->sendGroupEditRequest(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;)V
```

Model declarations: `Lcom/linkedin/android/groups/create/GroupsFormFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`. See the model inventory for field types.

<a id="20fcbb4a09225eed"></a>

## access$000

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/bottomsheet/GroupsDashBottomSheetCreatorHelper;->access$000(Lcom/linkedin/android/groups/dash/bottomsheet/GroupsDashBottomSheetCreatorHelper;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Central routes: `LAUNCH_ALERT`.
Path/URL literals (presence does not prove endpoint use): `/psettings/group`.

<a id="814a9b8459c51a22"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/groups/dash/bottomsheet/GroupsGenericBottomSheetFragment$renderRbaPebbleInfoBottomSheet$subtitleLinkAction$1$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a547378`.

<a id="f0b36135e9ee5f39"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/bottomsheet/GroupsGenericBottomSheetFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a547378`.

<a id="b6c89d0dcbfe102b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl$3;-><init>(Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="78bfd8d9112dc7be"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `doRecommendPostGroupsDashPostRecommendation` | `toString(m(field:Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;->groupsGraphQLClient Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;,voyagerGroupsDashPostRecommendation.d0e9f810d464a9f09f67e78cc76aab3c,RecommendGroupsPost))` | Unknown |

Persisted queries: `voyagerGroupsDashPostRecommendation.74f44911c6834edf9d96342b4b2e9a26`, `voyagerGroupsDashPostRecommendation.d0e9f810d464a9f09f67e78cc76aab3c`.
Response fields: `doRecommendPostGroupsDashPostRecommendation`, `groupsDashPostRecommendationByPost`.
Model declarations: `Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl$3;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPostRecommendationInfo;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="6a9f1a8f82b32e9d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl$6;-><init>(Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;ZZLorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d121ef8698f46e11"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl$6;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `GROUPS_DASH`.
Model declarations: `Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl$6;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="3034e5635a67e453"></a>

## fetchGroup

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;->fetchGroup(Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Z)Landroidx/lifecycle/LiveData;
```


<a id="22f00f34750f5d6d"></a>

## fetchGroupFromCache

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;->fetchGroupFromCache(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="b20e7d21318db989"></a>

## saveGroupToCache

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;->saveGroupToCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`. See the model inventory for field types.

<a id="b700bfa3683aee80"></a>

## onMembershipUpdateResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsEntityFeature;->onMembershipUpdateResponse(Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`. See the model inventory for field types.

<a id="127ae1f15561ee07"></a>

## pinGroupPostAction

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsEntityFeature;->pinGroupPostAction(Lcom/linkedin/android/pegasus/gen/common/Urn;Z)V
```


<a id="3756f659fffff7c3"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsEntityFragment$$ExternalSyntheticLambda4;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/groups/dash/entity/GroupsEntityFragment;`, `Lcom/linkedin/android/groups/dash/entity/GroupsPromotionsFeature;`, `Lcom/linkedin/android/groups/dash/entity/pinpost/GroupsPinPostViewData;`, `Lcom/linkedin/android/groups/entity/GroupsShareStatusFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPromotion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPromotionActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/PostRecommendationPerformedAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/RecommendationUseCase;`, `Lcom/linkedin/android/sharing/compose/dash/ShareData;`, `Lcom/linkedin/android/sharing/framework/ShareSuccessViewData;`. See the model inventory for field types.

<a id="0f3e661d04a890b4"></a>

## getGraphQLRequestBuilder

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsEntityUpdatesFeature;->getGraphQLRequestBuilder(IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `highlightedUpdateUrn` | `register:v9` | Unknown |
| `groupId` | `valueOf(longValue(register:v9),register:v1)` | Unknown |

Persisted queries: `voyagerFeedDashGroupsUpdates.28d96517e0d809a431e2bff34823a3b8`, `voyagerFeedDashGroupsUpdates.b376d43831371ab1ea0aa4cb882242e8`, `voyagerFeedDashGroupsUpdates.b8871f1643a38e2adb9203187d7db830`.
Response fields: `feedDashGroupsUpdatesByGroupsFeed`, `feedDashGroupsUpdatesByGroupsRecommendedFeed`, `feedDashGroupsUpdatesByHighlightedFeedForGroups`.
Model declarations: `Lcom/linkedin/android/groups/dash/entity/GroupsEntityUpdatesFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="76f1319a2eb8467f"></a>

## setPromotionsViewData

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsPromotionsFeature;->setPromotionsViewData(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPromotionUseCase;`. See the model inventory for field types.

<a id="81ea58be9224c393"></a>

## markGroupPromotionAction

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/groups/dash/entity/GroupsPromotionsRepository;->markGroupPromotionAction(ILcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="12aa72a3c07b312f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/autoapproval/GroupsSelectApprovalCriteriaPresenter$handleHeaderText$learnMoreClickableSpan$1;-><init>(Lcom/linkedin/android/groups/dash/entity/autoapproval/GroupsSelectApprovalCriteriaPresenter;Lcom/linkedin/android/litrackinglib/metric/Tracker;[Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/136444`.

<a id="378de2173ca774d4"></a>

## getDashUpdateGraphQLRequestBuilder

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/groups/dash/entity/pendingpost/GroupsManagePostsUpdateFeature;->getDashUpdateGraphQLRequestBuilder(II)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Persisted queries: `voyagerFeedDashGroupsUpdates.2d3a4c804df5fe8e040a5b04106f7974`, `voyagerFeedDashGroupsUpdates.64814e71e0420df410a5d7b0932db2cf`, `voyagerFeedDashGroupsUpdates.aac65dcb42a18c3d20407965ec7a3e61`, `voyagerFeedDashGroupsUpdates.b6ca9aa41ae018b49ed70a111030eaf3`.
Response fields: `feedDashGroupsUpdatesByGroupsAdminPendingFeed`, `feedDashGroupsUpdatesByGroupsAdminPendingFocusedFeed`, `feedDashGroupsUpdatesByGroupsAdminPendingOthersFeed`, `feedDashGroupsUpdatesByGroupsSuggestedFeed`.
Model declarations: `Lcom/linkedin/android/groups/dash/entity/pendingpost/GroupsManagePostsUpdateFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="6e0415d311195d11"></a>

## submitPostNetworkCall

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/recommendations/GroupsRecommendationsRepositoryImpl;->submitPostNetworkCall(Lorg/json/JSONObject;Landroid/net/Uri;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="f6536cc75d8fb127"></a>

## updatePostRecommendationAction

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/entity/recommendations/GroupsRecommendationsRepositoryImpl;->updatePostRecommendationAction(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/PostRecommendationPerformedAction;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/RecommendationUseCase;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Central routes: `GROUPS_RECOMMENDATIONS`.

<a id="45eff6eab0ee4884"></a>

## updateGroupMemberships

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/managemembers/GroupsDashManageMembersFeature;->updateGroupMemberships(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Model declarations: `Lcom/linkedin/android/groups/dash/managemembers/GroupsDashManageMembersFeature;`. See the model inventory for field types.

<a id="f170f64b008b6581"></a>

## getRequestForPage

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl$$ExternalSyntheticLambda1;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `membershipStatuses` | `asList(None)` | Unknown |
| `onlyFirstDegreeConnections` | `field:Ljava/lang/Boolean;->TRUE Ljava/lang/Boolean;` | Unknown |
| `membershipStatuses` | `register:v5` | Unknown |
| `useCase` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipsNonSearchableUseCase;->CORE_CREATOR Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipsNonSearchableUseCase;` | Unknown |

Persisted queries: `voyagerGroupsDashGroupMemberships.19a443fe899b9031f415a8eeed270612`, `voyagerGroupsDashGroupMemberships.9ad3b8e397890308f8ada31a47a96363`.
Response fields: `groupsDashGroupMembershipsByMembershipStatuses`, `groupsDashGroupMembershipsByNonSearchableUseCase`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipsCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipsNonSearchableUseCase;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="cb10287325ac60e7"></a>

## getRequestForPage

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl$$ExternalSyntheticLambda3;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `groupUrn` | `field:Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl$$ExternalSyntheticLambda3;->f$1 Ljava/lang/String;` | Unknown |
| `typeaheadQuery` | `register:v1` | Unknown |
| `useCase` | `register:v5` | Unknown |
| `count` | `valueOf(register:v11)` | Unknown |
| `filters` | `register:v11` | Unknown |
| `start` | `register:v10` | Unknown |

Persisted queries: `voyagerGroupsDashGroupMemberships.5ff0d89b527103307985d162b13a6f3d`.
Response fields: `groupsDashGroupMembershipsBySearchableUseCase`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipsCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipsSearchableUseCase;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="e2eb918cb91d3baa"></a>

## fetchGroupAdminSettings

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;->fetchGroupAdminSettings(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Z)Landroidx/lifecycle/LiveData;
```


<a id="1f1fca3bd0bc32a0"></a>

## fetchMembersList

DEX: `classes3.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;->fetchMembersList(Ljava/lang/String;ILjava/lang/String;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/paging/PagedConfig;)Landroidx/lifecycle/MediatorLiveData;
```


<a id="9756bf20a37e68a0"></a>

## updateSingleGroupMembershipStatus

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;->updateSingleGroupMembershipStatus(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="5854b4f70ff9f931"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository$2;-><init>(Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;ZLcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="8891f1fd9cbf69f9"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository$2;-><init>(Lcom/linkedin/android/growth/onboarding/OnboardingDashRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/util/ArrayList;ZLcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9d3d98624453b385"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository$2;-><init>(Lcom/linkedin/android/notifications/multisetting/NotificationsMultiSettingRepository;Ljava/lang/String;ZLcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="7f1125b72209a847"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository$2;-><init>(Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;ZLcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="96b12509b60ace4d"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `isUser` | `valueOf(register:v5)` | Unknown |
| `productUrn` | `toString(register:v4)` | Unknown |
| `settingType` | `field:Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;->pagesPemTracker Lcom/linkedin/android/pages/PagesPemTracker;` | Unknown |
| `settingValue` | `valueOf(valueOf(register:v5))` | Unknown |
| `formElementInputs` | `toFormElementInputForInputList(register:v4)` | Unknown |
| `turnOnOpenToWork` | `valueOf(register:v5)` | Unknown |

Persisted queries: `voyagerGroupsDashGroupPostPinsV2.8fe3e3b2135049cb1a8541653cd2f869`, `voyagerGroupsDashGroupPostPinsV2.d9bed0c757807c2edd3a1cc0a68e97c8`, `voyagerJobsDashOpenToWorkPreferencesFormElementInput.93c58be594582d2c039b3fa6dc0448ab`, `voyagerOrganizationDashProductUsageSurveys.ac818b513b3ea888b81ffa08e83c2ed9`, `voyagerPropsDashPropsHomeCards.7385d82619846080cecdbee4402119f5`.
Response fields: `doPinPostGroupsDashGroupPostPinsV2`, `doSaveProductUserResponseOrganizationDashProductUsageSurveys`, `doSubmitFormJobsDashOpenToWorkPreferencesFormElementInput`, `doUnpinPostGroupsDashGroupPostPinsV2`, `doUpdateTypeSettingPropsDashPropsHomeCards`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="73c742e0210e4633"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/groups/entity/GroupsEntityHelper$$ExternalSyntheticLambda0;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `skillName` | `register:v5` | Unknown |
| `vanityNameContext` | `register:v4` | Unknown |

Central routes: `FEED_DASH_SAVE_STATES`.
Persisted queries: `voyagerJobsDashSkillAssessmentCards.a687b441ad87caa019a5e023f4af126b`.
Response fields: `jobsDashSkillAssessmentCardsBySkillName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobAlertCreationChannel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SkillAssessmentCard;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="4848ef19274485e6"></a>

## getRequestForPage

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/groups/entity/GroupsEntityHelper$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="b090e9541558f4b8"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerFeedDashGroupsUpdates.28d96517e0d809a431e2bff34823a3b8`, `voyagerFeedDashGroupsUpdates.2d3a4c804df5fe8e040a5b04106f7974`, `voyagerFeedDashGroupsUpdates.64814e71e0420df410a5d7b0932db2cf`, `voyagerFeedDashGroupsUpdates.aac65dcb42a18c3d20407965ec7a3e61`, `voyagerFeedDashGroupsUpdates.b376d43831371ab1ea0aa4cb882242e8`, `voyagerFeedDashGroupsUpdates.b6ca9aa41ae018b49ed70a111030eaf3`, `voyagerFeedDashGroupsUpdates.b8871f1643a38e2adb9203187d7db830`, `voyagerGroupsDashGroupAdminSettings.4df6d7054e056304e40a552864a9fbed`, `voyagerGroupsDashGroupAdminSettings.8a7c5490658cb3b99194b10e28d1b6d5`, `voyagerGroupsDashGroupInsights.df0c5704a18baa6ff19ffdf353ee2ace`, `voyagerGroupsDashGroupMemberships.19a443fe899b9031f415a8eeed270612`, `voyagerGroupsDashGroupMemberships.51b95b774f55b38d89b7342f0b7c6041`, `voyagerGroupsDashGroupMemberships.5ff0d89b527103307985d162b13a6f3d`, `voyagerGroupsDashGroupMemberships.dd5bd8ba21708b057103c8abe03c1f54`, `voyagerGroupsDashGroupMemberships.ebc5bcbf5bdd51197e0360183bf8a36d`, `voyagerGroupsDashGroupPostPinsV2.0255ce7292f5e3983a838bebe3e06411`, `voyagerGroupsDashGroupPostPinsV2.8fe3e3b2135049cb1a8541653cd2f869`, `voyagerGroupsDashGroupPostPinsV2.d9bed0c757807c2edd3a1cc0a68e97c8`, `voyagerGroupsDashGroupPromotions.a13ac421fe9489156dfa0eefc9ee0a32`, `voyagerGroupsDashGroups.65aec64d9bc8a2e2a28d72b3ba479582`, `voyagerGroupsDashGroups.87aec9e233ac83bb6d7426598f798795`, `voyagerGroupsDashGroups.d8bb3b13d0fbf6ba4a663c29da58a3a9`, `voyagerGroupsDashGroups.f9947d514a15d572e8f9140575b1dc4c`, `voyagerGroupsDashGroupsPlus.df4a4b3c4233bb9f9f532e4313416434`, `voyagerGroupsDashPostRecommendation.74f44911c6834edf9d96342b4b2e9a26`, `voyagerGroupsDashPostRecommendation.d0e9f810d464a9f09f67e78cc76aab3c`.

<a id="8a10481cdb9b1d43"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;-><init>()V
```


<a id="6bd02f2b91988ff4"></a>

## groupsById

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;->groupsById(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `groupUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerGroupsDashGroups.87aec9e233ac83bb6d7426598f798795`.
Response fields: `groupsDashGroupsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`. See the model inventory for field types.

<a id="8e292af32e877d30"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/info/GroupsInfoFragment$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/groups/info/GroupsInfoFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingUserAction;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://members.linkedin.com/linkedin-black-voices-to-follow-and-amplify-module`, `https://www.linkedin.com/help/linkedin/answer/a700698`, `https://www.linkedin.com/legal/professional-community-policies`.

<a id="f2067945b06a6f00"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/groups/memberlist/GroupsMembersListFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="2e5ae35c178b03c6"></a>

## getRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/groups/sdui/GroupsMembershipRefreshQueryProvider;->getRequest(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `groupUrn` | `parameter:arg0` | Unknown |
| `membershipStatuses` | `listOf(None)` | Unknown |

Persisted queries: `voyagerGroupsDashGroupMemberships.dd5bd8ba21708b057103c8abe03c1f54`.
Response fields: `groupsDashGroupMembershipsByMembershipStatuses`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipStatus;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="b859d131bf6bc97f"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/util/GroupsDashViewUtils$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/119834`.

<a id="657f971320daa9b2"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/util/GroupsDashViewUtils$4;-><init>(Landroid/content/Context;Lcom/linkedin/android/infra/webviewer/WebRouterUtil;Lcom/linkedin/android/litrackinglib/metric/Tracker;Ljava/lang/String;[Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a787436`.

<a id="d72caf37b5e97a92"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/util/GroupsDashViewUtils$4;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a787436`.

<a id="d82853106daf6319"></a>

## getErrorMessage

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/groups/util/GroupsDashViewUtils;->getErrorMessage(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/Throwable;Ljava/lang/String;)Ljava/lang/String;
```


<a id="d52ca851e218fcea"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/groups/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="09c951eaae4de304"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/groups/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
