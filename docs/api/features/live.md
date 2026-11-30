# live: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [realtimeGraphQLHeaderProvider](#a62617f198f05a7c) |  |  |
| [onChanged](#a451f62cf969b2b1) | arg0: java.lang.Object |  |
| [getMuteToggleGraphQLRequestBuilder](#99c80821040ee037) | arg0: java.lang.String, arg1: boolean | voyagerSocialDashPermissions.8c1da86caa1857d6547bd26159ae470a |
| [getToggleActionRequester](#7fe4ac5c6d7e0edf) | arg0: com.linkedin.data.lite.DataTemplate, arg1: com.bitmovin.analytics.DefaultCollector |  |
| [onResponse](#1024ee3b3acdf97f) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<init>](#8e9d7b7ae4e50ea7) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: com.linkedin.android.live.LiveMuteBannerProvider, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.SocialPermissions |  |
| [toggleNetworkOff](#b899398f3b3809b3) | arg0: java.util.Map |  |
| [toggleNetworkOn](#d878fd1324739653) | arg0: java.util.Map |  |
| [toggleUi$2](#b053dec3ece9b1a7) | arg0: boolean |  |
| [invoke](#c830dbb7b5845623) | arg0: java.lang.Object | voyagerLearningDashLearningCourses.19e380a343f9f5179cf1eda10be0ee4a, voyagerLearningDashLearningCourses.71cecb3efc09c445fe9ce06a5448e37a |
| [invoke](#26b49253e093dfef) |  | voyagerIdentityDashOpenToCards.c014867ff8299583ab51d7af48099d03 |
| [onClick](#cc1d097ae4321827) | arg0: android.view.View | MARKETPLACES_DASH_REVIEW_INVITATION_FORM |
| [onViewCreated](#a1b47706f72fff90) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [invokeSuspend](#8168e3bec873cfbe) | arg0: java.lang.Object |  |
| [onEvent](#72a0b03a8eea6f74) | arg0: java.lang.Object |  |
| [onChanged](#1c29ce892b7230a6) | arg0: java.lang.Object |  |
| [subscribeWithGraphQLQuery](#d3c52c9beb756db9) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.data.lite.DataTemplateBuilder, arg2: java.lang.String |  |
| [<clinit>](#67d0c0dfe6ac6a84) |  | liveVideoVoyagerFeedDashLiveUpdates.5e8e27de7d3e957324f1e7e3ed15feb3, liveVideoVoyagerFeedDashLiveUpdates.8e788104772a46407ccbfc3777bd4e50, liveVideoVoyagerFeedDashLiveUpdatesRealtimeDecoration.6cdd55844aa30fbffc439f8cc16bdd9c, liveVideoVoyagerSocialDashRealtimeDecoration.6d0907b09d16c07136ebb2866768b992, liveVideoVoyagerSocialDashRealtimeDecoration.a4dd02e9a3737a827bd19a4df4e80534, liveVideoVoyagerSocialDashRealtimeDecoration.d582f4e5d29389f192b7b5aa335daba0, voyagerSocialDashPermissions.8c1da86caa1857d6547bd26159ae470a |
| [<init>](#e60a8e3cbaa47bb2) |  |  |
| [<clinit>](#d6c9a6af1e728cf7) |  |  |
| [getDataBinder](#f0b8a89707c2e1fb) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#e7e3817a7c94f0f6) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |

<a id="a62617f198f05a7c"></a>

## realtimeGraphQLHeaderProvider

DEX: `classes4.dex`. Return: `com.linkedin.android.messaging.realtime.RealtimeGraphQLHeaderProvider`.

```text
Lcom/linkedin/android/live/LiveApplicationModule;->realtimeGraphQLHeaderProvider()Lcom/linkedin/android/messaging/realtime/RealtimeGraphQLHeaderProvider;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/GraphQLQueryParams$Builder;`. See the model inventory for field types.

<a id="a451f62cf969b2b1"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveCommentsFeature$$ExternalSyntheticLambda4;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/live/LiveCommentsFeature$$ExternalSyntheticLambda4;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Commenter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/realtime/CommentAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/realtime/CommentEvent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="99c80821040ee037"></a>

## getMuteToggleGraphQLRequestBuilder

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/live/LiveMuteManager;->getMuteToggleGraphQLRequestBuilder(Ljava/lang/String;Z)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `build(register:v0)` | Unknown |

Persisted queries: `voyagerSocialDashPermissions.8c1da86caa1857d6547bd26159ae470a`.
Response fields: `updateSocialDashPermissions`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissionsForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissionsForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="7fe4ac5c6d7e0edf"></a>

## getToggleActionRequester

DEX: `classes5.dex`. Return: `com.linkedin.android.feed.framework.action.ToggleActionRequester`.

```text
Lcom/linkedin/android/live/LiveMuteManager;->getToggleActionRequester(Lcom/linkedin/data/lite/DataTemplate;Lcom/bitmovin/analytics/DefaultCollector;)Lcom/linkedin/android/feed/framework/action/ToggleActionRequester;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;`. See the model inventory for field types.

<a id="1024ee3b3acdf97f"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveMuteRequester$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="8e9d7b7ae4e50ea7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveMuteRequester;-><init>(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/live/LiveMuteBannerProvider;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;`. See the model inventory for field types.

<a id="b899398f3b3809b3"></a>

## toggleNetworkOff

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveMuteRequester;->toggleNetworkOff(Ljava/util/Map;)V
```


<a id="d878fd1324739653"></a>

## toggleNetworkOn

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveMuteRequester;->toggleNetworkOn(Ljava/util/Map;)V
```


<a id="b053dec3ece9b1a7"></a>

## toggleUi$2

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveMuteRequester;->toggleUi$2(Z)V
```

Model declarations: `Lcom/linkedin/android/live/LiveMuteRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;`. See the model inventory for field types.

<a id="c830dbb7b5845623"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/live/LiveReactionsPresenter$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `lyndaVideoUrn` | `toString(register:v9)` | Unknown |
| `lyndaCourseUrn` | `toString(register:v9)` | Unknown |

Persisted queries: `voyagerLearningDashLearningCourses.19e380a343f9f5179cf1eda10be0ee4a`, `voyagerLearningDashLearningCourses.71cecb3efc09c445fe9ce06a5448e37a`.
Response fields: `learningDashLearningCoursesByLyndaCourse`, `learningDashLearningCoursesByLyndaVideo`.
Model declarations: `Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesViewData;`, `Lcom/linkedin/android/learning/jobpreferences/internalpreferences/OpenToInternalPreferencesDetailsViewData;`, `Lcom/linkedin/android/marketplaces/opentovolunteer/OpenToVolunteerDetailsViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/opento/OpenToDetailsCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/InternalMobilityPreferenceFormPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/filter/LibraFilterGroup;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="26b49253e093dfef"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/live/LiveStreamViewerFragment$$ExternalSyntheticLambda3;->invoke()Ljava/lang/Object;
```

Persisted queries: `voyagerIdentityDashOpenToCards.c014867ff8299583ab51d7af48099d03`.
Response fields: `doShowVolunteerJobCollectionIdentityDashOpenToCards`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="cc1d097ae4321827"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveStreamViewerPresenter$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Central routes: `MARKETPLACES_DASH_REVIEW_INVITATION_FORM`.
Model declarations: `Lcom/linkedin/android/careers/company/CompanyInterestLandingCompanyPostsViewData;`, `Lcom/linkedin/android/libra/LibraFilterFormViewModel;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/MarketplacesReviewFormFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/EntityInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInputValue;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/131796`, `https://www.linkedin.com/verify/`.

<a id="a1b47706f72fff90"></a>

## onViewCreated

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveVideoCaptionSelectionBottomSheetFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="8168e3bec873cfbe"></a>

## invokeSuspend

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/live/LiveVideoManager$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/hiring/promote/JobPromotionAggregateResponse;`, `Lcom/linkedin/android/hiring/promote/JobPromotionPricingTierBaseFeature;`, `Lcom/linkedin/android/hiring/promote/PricingTierPromotedCardViewData;`, `Lcom/linkedin/android/hiring/promote/PricingTierPromotedPlusCardViewData;`, `Lcom/linkedin/android/hiring/trust/VerifiedHiringIDVerificationViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingFlowEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobStandardizedFields;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/StandardizedTitle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="72a0b03a8eea6f74"></a>

## onEvent

DEX: `classes5.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/live/LiveViewerCommentCardPresenter$2;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/hiring/opento/HiringPartnerItemViewData;`, `Lcom/linkedin/android/hiring/opento/ManageHiringAddToProfileFeature;`, `Lcom/linkedin/android/pages/member/productsmarketplace/OrganizationProductItemViewData;`, `Lcom/linkedin/android/pages/orgpage/components/entityCard/PagesAddSkillButtonViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationCallToActionUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProductAddSkillCallToAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionResultViewData;`. See the model inventory for field types.

<a id="1c29ce892b7230a6"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/LiveViewerCommentPresenter$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/infra/segment/ChameleonConfigPreviewDetailFragment;`, `Lcom/linkedin/android/lcp/company/CareersWaistjBottomSheetFragment;`, `Lcom/linkedin/android/learning/LearningVideoViewData;`, `Lcom/linkedin/android/libra/LibraRequestContext;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewInviteeConfirmationViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/AdaptiveTabSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileGeoLocation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OverflowAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SubActionUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/filter/LibraFilterQuery$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/filter/LibraFilterQuery;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationFormErrorMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/chameleon/ChameleonConfigDataI18n;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/chameleon/ChameleonConfigItem;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/LongActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="d3c52c9beb756db9"></a>

## subscribeWithGraphQLQuery

DEX: `classes3.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/live/LiveViewerRealtimeRepositoryImpl;->subscribeWithGraphQLQuery(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;)Landroidx/lifecycle/MutableLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="67d0c0dfe6ac6a84"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/graphql/LiveGraphQLClient;-><clinit>()V
```

Persisted queries: `liveVideoVoyagerFeedDashLiveUpdates.5e8e27de7d3e957324f1e7e3ed15feb3`, `liveVideoVoyagerFeedDashLiveUpdates.8e788104772a46407ccbfc3777bd4e50`, `liveVideoVoyagerFeedDashLiveUpdatesRealtimeDecoration.6cdd55844aa30fbffc439f8cc16bdd9c`, `liveVideoVoyagerSocialDashRealtimeDecoration.6d0907b09d16c07136ebb2866768b992`, `liveVideoVoyagerSocialDashRealtimeDecoration.a4dd02e9a3737a827bd19a4df4e80534`, `liveVideoVoyagerSocialDashRealtimeDecoration.d582f4e5d29389f192b7b5aa335daba0`, `voyagerSocialDashPermissions.8c1da86caa1857d6547bd26159ae470a`.

<a id="e60a8e3cbaa47bb2"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/graphql/LiveGraphQLClient;-><init>()V
```


<a id="d6c9a6af1e728cf7"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/live/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="f0b8a89707c2e1fb"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/live/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="e7e3817a7c94f0f6"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/live/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
