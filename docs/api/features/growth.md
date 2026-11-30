# growth: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<clinit>](#e0f3274ba9b3fd61) |  |  |
| [getDataBinder](#c55903543e00fc2d) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [call](#0ea6661695addeb2) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: android.os.Bundle |  |
| [fetchEncryptedMemberIdAndSendEvent](#d74de7b8ef1b0c33) | arg0: java.lang.String, arg1: boolean |  |
| [sendRequestWithGeoFenced](#db6f4d42ce7b676f) | arg0: java.lang.Runnable |  |
| [getSingularCookieConsentStatus](#96f73ab8e80b11e8) |  |  |
| [invokeSuspend](#c500347106aac02c) | arg0: java.lang.Object |  |
| [currentGameUrl](#14ba514fac5ab287) |  |  |
| [onCreate](#5759551e010c9f8f) | arg0: android.os.Bundle |  |
| [collect](#f3e9d64dc489954e) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [transform](#c16eaff602a6c7f6) | arg0: java.util.List, arg1: java.lang.Integer |  |
| [invokeSuspend](#8bf5a400e0814503) | arg0: java.lang.Object |  |
| [openGameInWebView](#bffd7600ec3d8ec5) | arg0: android.content.Context, arg1: com.linkedin.android.growth.appactivation.appwidgets.highlights.presenters.GuestGameType |  |
| [onViewCreated](#daa3169a3ddbd2c9) | arg0: android.view.View, arg1: android.os.Bundle | FEED |
| [fetchRecruiterCallsSetting](#8dd6f6e1dbda064f) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.tracking.v2.event.PageInstance | voyagerDirectcommsDashDirectConnectSettings.742e5252f7ba4e8eaea2509abb2ef359 |
| [updateRecruiterCallsSetting](#93662ce9e228bbb7) | arg0: boolean, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.architecture.clearable.ClearableRegistry | voyagerDirectcommsDashDirectConnectUpdateSettings.a9c6111b7bf790ad2d797cc40b406cc2 |
| [invoke](#f3a99745f4122986) | arg0: java.lang.Object |  |
| [invoke](#945d34dd6c1e0167) | arg0: java.lang.Object |  |
| [fetchUpdates](#e1ccbf9a03b9125e) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: boolean |  |
| [invoke](#0aa8d20048ae023e) | arg0: java.lang.Object |  |
| [getRequestForPage](#451c67dfd9002440) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerFeedDashProfileUpdates.3b251a03cbe73229167b0ea94aa3b243, voyagerFeedDashProfileUpdates.ead692302b1c4ead95b3ff4302e7cdc4 |
| [<init>](#9ec9406540f67418) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#62967dace64229ce) |  | JOB_POSTINGS |
| [onChanged](#825d0b7eba0f08da) | arg0: java.lang.Object |  |
| [trackMetricHttpStatus](#2238e615c9292879) | arg0: com.linkedin.android.datamanager.DataManagerException, arg1: java.lang.String |  |
| [onClick](#87c275f676badd02) | arg0: android.content.DialogInterface, arg1: int | JOBS_COLLECTION_SUBSCRIPTIONS |
| [<init>](#7f1903c130c3e1cb) | arg0: com.linkedin.android.growth.launchpad.LaunchpadRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.LaunchpadContext, arg4: java.lang.String, arg5: java.lang.String, arg6: java.lang.String, arg7: com.linkedin.android.pegasus.gen.common.Urn, arg8: java.lang.String, arg9: java.lang.String, arg10: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#5714d513b2f53c21) | arg0: com.linkedin.android.premium.uam.redeem.AtlasRedeemRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String, arg6: java.lang.String, arg7: java.util.List, arg8: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.TrackingContextForInput, arg9: java.lang.String, arg10: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#6c8f46e5e36a9261) | arg0: com.linkedin.android.trust.reporting.ReportingFormPageRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.semaphore.ContentSource, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: java.util.List, arg6: java.lang.String, arg7: java.lang.String, arg8: java.lang.Boolean, arg9: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#4c418329b2df24f6) |  | voyagerPremiumDashPremiumRedeemFlow.ed197437626ab49b0f9ab9e43f754dac, voyagerTrustDashContentReportingForm.81c2d0758203ee565e1b1c776c39ccb3 |
| [<init>](#28bedb0e971eb49f) | arg0: com.linkedin.android.growth.launchpad.ActionRecommendationRepository, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.actionrecommendation.ActionRecommendationSurface, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.actionrecommendation.OriginType, arg4: java.lang.String, arg5: java.lang.String, arg6: java.lang.String, arg7: java.lang.String, arg8: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.actionrecommendation.TriggerEntityType, arg9: com.linkedin.android.tracking.v2.event.PageInstance, arg10: com.linkedin.android.infra.data.FlagshipDataManager, arg11: java.lang.String |  |
| [<init>](#d289f304fa46ab20) | arg0: com.linkedin.android.growth.launchpad.LaunchpadRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.LaunchpadContext, arg6: java.util.ArrayList, arg7: java.lang.String, arg8: com.linkedin.android.pegasus.gen.common.Urn, arg9: java.lang.String, arg10: java.lang.String, arg11: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#916943d146d9a154) |  | voyagerLaunchpadDashActionRecommendationViews.146ea9107d37c7003b5b1e3a377c4886, voyagerLaunchpadDashLaunchpadViews.f00de4bdeeefe330840af0834b9efd54 |
| [buildLaunchpadRoute](#4bfe83f9002a9e75) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.LaunchpadContext, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: java.lang.String, arg6: java.lang.String | LAUNCHPAD_CARD_V2 |
| [fetchLaunchpadView](#293d5b435e5660c9) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.LaunchpadContext, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: java.lang.String, arg6: java.lang.String, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: com.linkedin.android.architecture.clearable.ClearableRegistry |  |
| [newTransformationConfig](#5f25df599fc640d4) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.feed.framework.update.UpdateViewDataProvider, arg2: com.linkedin.android.architecture.feature.FeatureViewModel |  |
| [newTransformationConfig](#ffb470da18bb3bbb) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.feed.framework.update.UpdateViewDataProvider, arg2: com.linkedin.android.architecture.feature.FeatureViewModel |  |
| [onViewCreated](#20f9c0644cbfa9d2) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [processLoginArgs](#ba860d2d139d5947) |  |  |
| [invoke](#a6d22e5d1a6a937c) | arg0: java.lang.Object |  |
| [invoke](#bc929ef55afa4c37) | arg0: java.lang.Object |  |
| [shouldShowGuestExperience](#9a25192998f81867) | arg0: android.os.Bundle |  |
| [onClick](#5d403ad7d3a5d0e9) | arg0: android.view.View |  |
| [onClick](#cc3006a4d0e33161) | arg0: android.view.View |  |
| [<init>](#97ea55e286d220e2) | arg0: com.linkedin.android.datamanager.DataManager |  |
| [<init>](#3cbe11eefcfc64b8) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String |  |
| [<init>](#7480124e81945c31) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: int |  |
| [<init>](#c0c961f32418b05e) | arg0: com.linkedin.android.settings.GlobalAlertsRepository, arg1: com.linkedin.android.datamanager.DataManager |  |
| [getDataManagerRequest](#511372fb9a889ec3) |  | APP_ACTIVATION_ENCRYPTION, LAUNCH_ALERT, PROFILE_DASH_SELF_IDENTIFICATION |
| [getDeferredDeepLink](#8228741022a0e467) |  |  |
| [getTextWithHelpCenterLink](#b0dff6c0fb57e595) | arg0: android.content.Context, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.infra.webviewer.WebRouterUtil, arg5: com.linkedin.android.litrackinglib.metric.Tracker |  |
| [onLoadWithArgument](#2dc095e0379c82ac) | arg0: java.lang.Object | voyagerHiringDashJobPostingFlowEligibilities.5e3b318f87b3684e03211633810ab8ee, voyagerOnboardingDashOnboardingStep.4ec6f2236cda4c74e2fe6f2a9d674666 |
| [onChanged](#5afacd8f3ff533c9) | arg0: java.lang.Object |  |
| [getGeoByIp](#5d2d17a2759864cd) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [onRealTimeResourceReceived](#4609104c1845e25c) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [changeEmail](#0acc63cad10000fd) | arg0: java.lang.String, arg1: java.lang.String |  |
| [getEmailToConfirm](#c25949d1a0d32563) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [saveUserIntent](#c999f19f548951cd) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.onboarding.goal.GoalState, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [buildStepGraphQLLiveData](#0d8f59117856f040) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchNextStep](#35cebd7e3c0919a6) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.onboarding.OnboardingStepType, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance | voyagerOnboardingDashOnboardingStep.3581b0019c89c339baed49687bc7686f |
| [markStepWithUserAction](#d09330588f009929) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.onboarding.OnboardingStepType, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.onboarding.OnboardingUserAction, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDeeplinkIntent](#b22a54b87df6ab3d) | arg0: android.content.Context, arg1: androidx.collection.ArrayMap, arg2: java.lang.String, arg3: com.linkedin.android.deeplink.routes.LinkingRoutes, arg4: com.google.android.gms.common.internal.zzv |  |
| [confirmEmailWithChallenge](#7afb1c99554c915f) |  |  |
| [<init>](#c9f927f41ede9431) | arg0: com.linkedin.android.growth.onboarding.ProfileDashRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#6de9da7d9f2aa4ac) |  | PROFILE_DASH, voyagerIdentityDashProfiles.f3eabbfa5c523c4af4d29c7de3a4a33e |
| [<init>](#1566608e57142969) | arg0: com.linkedin.android.growth.onboarding.ProfileDashRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.String, arg5: org.json.JSONObject, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: int |  |
| [getDataManagerRequest](#b69b274cf4b6bc6a) |  | PROFILE_DASH |
| [fetchProfileWithVersionTag](#fda2580757dca166) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [updateProfile](#5b01268e217ea730) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Profile$Builder, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [updateProfileWithSubResources](#f7650d53105d6a82) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Profile$Builder, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Position, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Education, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [checkUnderage](#173509cc57c32ff0) | arg0: com.linkedin.android.pegasus.merged.gen.common.Date, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [confirmEmailWithPinChallenge](#df9f6f11afd4b022) |  |  |
| [invoke](#d6108071898cbced) | arg0: java.lang.Object | voyagerOnboardingDashOnboardingStep.8cd1d90faaf45241318026d5fdcbaa80 |
| [onChanged](#ee39f82e14a56e62) | arg0: java.lang.Object |  |
| [onChanged](#44270cfe152a4513) | arg0: java.lang.Object |  |
| [setPrefilledTypeaheadResult](#22467584a73c8a7f) | arg0: com.linkedin.android.pegasus.gen.voyager.typeahead.TypeaheadType, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.growth.onboarding.opento.OnboardingOpenToFeature$TypeaheadResults |  |
| [onClick](#79d7137baf34d726) | arg0: android.view.View |  |
| [fetchProfile](#a2b61b426748d134) |  |  |
| [onChanged](#cb0ad75e31dad899) | arg0: java.lang.Object |  |
| [onChanged](#5bcf9c0ff96fd0b9) | arg0: java.lang.Object |  |
| [onViewCreated](#b23882474a2130f4) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onChanged](#c9a6641fd4391f83) | arg0: java.lang.Object |  |
| [onChanged](#b30adce2c97540e9) | arg0: java.lang.Object |  |
| [fetchIndustryAndUpdateProfile](#c8fa06bcbd18bb8a) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Profile$Builder |  |
| [invoke](#0cb77c7dadffb2f0) | arg0: java.lang.Object |  |
| [<init>](#242cccde93e606ee) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.profile.components.ProfileRepository, arg3: com.linkedin.android.growth.onboarding.reonboarding.ReonboardingPositionConfirmationDetailsTransformer, arg4: com.linkedin.android.infra.shared.MemberUtil |  |
| [onClick](#b8a848a149b37705) | arg0: android.view.View |  |
| [<init>](#148f404885239522) | arg0: com.linkedin.android.litrackinglib.metric.Tracker, arg1: com.linkedin.android.infra.di.util.Reference, arg2: com.linkedin.android.infra.presenter.PresenterFactory, arg3: com.linkedin.android.infra.navigation.NavigationController, arg4: com.linkedin.android.growth.onboarding.segments.OnboardingOpenToUtils, arg5: com.linkedin.android.infra.shared.BannerUtil, arg6: com.linkedin.android.infra.shared.BannerUtilBuilderFactory, arg7: com.linkedin.android.infra.network.I18NManager |  |
| [<init>](#ef2989ff738184a5) | arg0: android.content.Context, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.infra.di.util.Reference, arg3: com.linkedin.android.infra.network.I18NManager, arg4: com.linkedin.android.infra.webviewer.WebRouterUtil, arg5: com.linkedin.android.growth.onboarding.segments.OnboardingOpenToUtils, arg6: com.linkedin.android.infra.shared.BannerUtil, arg7: com.linkedin.android.infra.shared.BannerUtilBuilderFactory, arg8: com.linkedin.android.infra.navigation.NavigationController |  |
| [onClick](#2d36046727b0013e) | arg0: android.view.View |  |
| [onCreateDialog](#491c088f6d780753) | arg0: android.os.Bundle |  |
| [onPrimaryCtaTapped](#e25f6ae09342a22b) | arg0: com.linkedin.android.growth.registration.join.splitform.JoinSplitFormPresenter |  |
| [<clinit>](#d5dcecf500375c4a) |  | EMAIL, MEMBER_EMAIL_ADDRESS, ONBOARDING_STEP_DASH |
| [loadTakeovers](#6ebb2c06bab92e89) |  | MUX |
| [launch](#7f685e68fba31284) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.LaunchpadCard | GROWTH_ONBOARDING_HANDLES_DASH |
| [deepLinkEmailManagementController](#6a9edf56df2b5129) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.networking.interfaces.RequestFactory, arg2: android.content.Context |  |
| [emailManagementController](#3ec358b3a4217b24) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.networking.interfaces.RequestFactory, arg2: android.content.Context |  |
| [pinEmailConfirmationController](#056ba130b4143072) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.networking.interfaces.RequestFactory, arg2: android.content.Context |  |

<a id="e0f3274ba9b3fd61"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="c55903543e00fc2d"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/growth/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="0ea6661695addeb2"></a>

## call

DEX: `classes.dex`. Return: `android.os.Bundle`.

```text
Lcom/linkedin/android/growth/appactivation/MeridianUpsellProvider;->call(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Landroid/os/Bundle;)Landroid/os/Bundle;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/`.

<a id="d74de7b8ef1b0c33"></a>

## fetchEncryptedMemberIdAndSendEvent

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/appactivation/SingularCampaignTrackingManager;->fetchEncryptedMemberIdAndSendEvent(Ljava/lang/String;Z)V
```


<a id="db6f4d42ce7b676f"></a>

## sendRequestWithGeoFenced

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/appactivation/SingularCampaignTrackingManager;->sendRequestWithGeoFenced(Ljava/lang/Runnable;)V
```


<a id="96f73ab8e80b11e8"></a>

## getSingularCookieConsentStatus

DEX: `classes2.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/growth/appactivation/SingularCampaignTrackingRepository;->getSingularCookieConsentStatus()Z
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="c500347106aac02c"></a>

## invokeSuspend

DEX: `classes7.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/appactivation/appfinder/AppFinderDataUtils$search$result$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="14ba514fac5ab287"></a>

## currentGameUrl

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/growth/appactivation/appwidgets/highlights/GuestGameWebViewerFragment;->currentGameUrl()Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/games/`.

<a id="5759551e010c9f8f"></a>

## onCreate

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/appactivation/appwidgets/highlights/GuestGameWebViewerFragment;->onCreate(Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/games/`.

<a id="f3e9d64dc489954e"></a>

## collect

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/appactivation/appwidgets/highlights/VideoHighlightsDataUtils$fetchWidgetState$$inlined$map$2;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="c16eaff602a6c7f6"></a>

## transform

DEX: `classes3.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/growth/appactivation/appwidgets/highlights/VideoHighlightsTransformer;->transform(Ljava/util/List;Ljava/lang/Integer;)Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/actor/ActorComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/header/HeaderComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LargeSingleVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LinkedInVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/appactivations/WidgetImageShape;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorArtifact;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/Thumbnail;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/`.

<a id="8bf5a400e0814503"></a>

## invokeSuspend

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/appactivation/appwidgets/highlights/utils/HighlightsWidgetUtils$updateAllWidgets$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Path/URL literals (presence does not prove endpoint use): `/feed`.

<a id="bffd7600ec3d8ec5"></a>

## openGameInWebView

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/appactivation/appwidgets/highlights/utils/WidgetNavigationUtils;->openGameInWebView(Landroid/content/Context;Lcom/linkedin/android/growth/appactivation/appwidgets/highlights/presenters/GuestGameType;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/games/`.

<a id="daa3169a3ddbd2c9"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/directcomms/RecruiterCallsCallingScreenFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Central routes: `FEED`.

<a id="8dd6f6e1dbda064f"></a>

## fetchRecruiterCallsSetting

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/directcomms/RecruiterCallsSettingsRepositoryImpl;->fetchRecruiterCallsSetting(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Persisted queries: `voyagerDirectcommsDashDirectConnectSettings.742e5252f7ba4e8eaea2509abb2ef359`.
Response fields: `directcommsDashDirectConnectSettingsByDirectConnectSettings`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/directcomms/DirectCommsSettings;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="93662ce9e228bbb7"></a>

## updateRecruiterCallsSetting

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/directcomms/RecruiterCallsSettingsRepositoryImpl;->updateRecruiterCallsSetting(ZLjava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `allowRecruiterCalls` | `valueOf(parameter:arg0)` | Unknown |
| `origin` | `register:v5` | Unknown |

Persisted queries: `voyagerDirectcommsDashDirectConnectUpdateSettings.a9c6111b7bf790ad2d797cc40b406cc2`.
Response fields: `doUpdateAllowRecruiterCallsSettingV2DirectcommsDashDirectConnectUpdateSettings`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="f3a99745f4122986"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/insightshub/InsightsHubFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/growth/insightshub/InsightsHubArgument;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="945d34dd6c1e0167"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/launchpad/ActionRecommendationFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/growth/launchpad/ActionRecommendationArgument;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="e1ccbf9a03b9125e"></a>

## fetchUpdates

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/launchpad/ActionRecommendationFeedUpdateFeature;->fetchUpdates(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Z)Landroidx/lifecycle/LiveData;
```


<a id="0aa8d20048ae023e"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadContextualLandingFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/growth/launchpad/LaunchpadArgument;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/attribute/Attribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/attribute/JobSearchQuery;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="451c67dfd9002440"></a>

## getRequestForPage

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadContextualLandingFeedUpdateRepository$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerFeedDashProfileUpdates.3b251a03cbe73229167b0ea94aa3b243`, `voyagerFeedDashProfileUpdates.ead692302b1c4ead95b3ff4302e7cdc4`.
Response fields: `feedDashProfileUpdatesByMemberFeed`, `feedDashProfileUpdatesByMemberShareFeed`.
Model declarations: `Lcom/linkedin/android/growth/launchpad/LaunchpadContextualLandingFeedUpdateRepository$$ExternalSyntheticLambda0;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="9ec9406540f67418"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadContextualLandingRepository$fetchClaimableJobPostings$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="62967dace64229ce"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadContextualLandingRepository$fetchClaimableJobPostings$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `JOB_POSTINGS`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/deco/jobs/shared/LCPListedJobPosting;`, `Lcom/linkedin/android/pegasus/gen/voyager/jobs/CompanyJobsMetadata;`. See the model inventory for field types.

<a id="825d0b7eba0f08da"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadFeature$$ExternalSyntheticLambda3;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/RedirectAction;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="2238e615c9292879"></a>

## trackMetricHttpStatus

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadFeature;->trackMetricHttpStatus(Lcom/linkedin/android/datamanager/DataManagerException;Ljava/lang/String;)V
```


<a id="87c275f676badd02"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadPresenter$1$$ExternalSyntheticLambda0;->onClick(Landroid/content/DialogInterface;I)V
```

Central routes: `JOBS_COLLECTION_SUBSCRIPTIONS`.
Model declarations: `Lcom/linkedin/android/pages/member/productsmarketplace/recommendation/ProductRecommendationReviewViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`. See the model inventory for field types.

<a id="7f1903c130c3e1cb"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository$1;-><init>(Lcom/linkedin/android/growth/launchpad/LaunchpadRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadContext;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="5714d513b2f53c21"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository$1;-><init>(Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/TrackingContextForInput;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="6c8f46e5e36a9261"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository$1;-><init>(Lcom/linkedin/android/trust/reporting/ReportingFormPageRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/semaphore/ContentSource;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/List;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Boolean;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="4c418329b2df24f6"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entityUrn` | `register:v1` | Unknown |
| `contentSource` | `register:v7` | Unknown |
| `contentAuthorUrn` | `register:v6` | Unknown |
| `currentInputs` | `register:v5` | Unknown |
| `currentPageUrn` | `register:v3` | Unknown |
| `requestedPageUrn` | `register:v2` | Unknown |
| `showDisinterestOption` | `register:v4` | Unknown |
| `redeemType` | `concat(m(load-reporting-,convertContentSourceForPem(register:v7)),-failed)` | Unknown |
| `coupon` | `register:v2` | Unknown |
| `customKey` | `register:v6` | Unknown |
| `encryptedData` | `register:v5` | Unknown |
| `priceValidationHash` | `register:v7` | Unknown |
| `trackingContext` | `register:v8` | Unknown |
| `currency` | `register:v4` | Unknown |

Persisted queries: `voyagerPremiumDashPremiumRedeemFlow.ed197437626ab49b0f9ab9e43f754dac`, `voyagerTrustDashContentReportingForm.81c2d0758203ee565e1b1c776c39ccb3`.
Response fields: `doRedeemV2PremiumDashPremiumRedeemFlow`, `trustDashContentReportingFormByReportingFormPage`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/redeem/PremiumRedeemResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/MultiStepFormPage;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata;`. See the model inventory for field types.

<a id="28bedb0e971eb49f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository$2;-><init>(Lcom/linkedin/android/growth/launchpad/ActionRecommendationRepository;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/ActionRecommendationSurface;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/OriginType;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/TriggerEntityType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="d289f304fa46ab20"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository$2;-><init>(Lcom/linkedin/android/growth/launchpad/LaunchpadRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadContext;Ljava/util/ArrayList;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="916943d146d9a154"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `surface` | `register:v8` | Unknown |
| `originType` | `register:v7` | Unknown |
| `originContext` | `register:v6` | Unknown |
| `triggerAction` | `register:v5` | Unknown |
| `triggerEntityUrn` | `register:v4` | Unknown |
| `triggerEntityName` | `register:v3` | Unknown |
| `triggerEntityType` | `register:v2` | Unknown |
| `currentCardType` | `register:v9` | Unknown |
| `currentCtaType` | `register:v6` | Unknown |
| `launchpadContext` | `register:v10` | Unknown |
| `formElementInputs` | `register:v8` | Unknown |
| `origin` | `register:v5` | Unknown |
| `sourceEntityUrn` | `register:v7` | Unknown |
| `vanityName` | `register:v3` | Unknown |

Persisted queries: `voyagerLaunchpadDashActionRecommendationViews.146ea9107d37c7003b5b1e3a377c4886`, `voyagerLaunchpadDashLaunchpadViews.f00de4bdeeefe330840af0834b9efd54`.
Response fields: `doSubmitAndGenerateViewLaunchpadDashLaunchpadViews`, `launchpadDashActionRecommendationViewsByUseCase`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/Origin$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/ActionRecommendationView;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="4bfe83f9002a9e75"></a>

## buildLaunchpadRoute

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository;->buildLaunchpadRoute(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadContext;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;
```

Central routes: `LAUNCHPAD_CARD_V2`.

<a id="293d5b435e5660c9"></a>

## fetchLaunchpadView

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/launchpad/LaunchpadRepository;->fetchLaunchpadView(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadContext;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadContext;`. See the model inventory for field types.

<a id="5f25df599fc640d4"></a>

## newTransformationConfig

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig`.

```text
Lcom/linkedin/android/growth/launchpad/contextualLanding/ActionRecommendationFeedTransformationConfigFactory;->newTransformationConfig(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/feed/framework/update/UpdateViewDataProvider;Lcom/linkedin/android/architecture/feature/FeatureViewModel;)Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;
```


<a id="ffb470da18bb3bbb"></a>

## newTransformationConfig

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig`.

```text
Lcom/linkedin/android/growth/launchpad/contextualLanding/LaunchpadContextualLandingFeedTransformationConfigFactory;->newTransformationConfig(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/feed/framework/update/UpdateViewDataProvider;Lcom/linkedin/android/architecture/feature/FeatureViewModel;)Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;
```


<a id="20f9c0644cbfa9d2"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/BaseLoginFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="ba860d2d139d5947"></a>

## processLoginArgs

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/BaseLoginFragment;->processLoginArgs()V
```

Path/URL literals (presence does not prove endpoint use): `/checkpoint/login-with-token`.

<a id="a6d22e5d1a6a937c"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/login/LoginFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse$Builder;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="bc929ef55afa4c37"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/login/LoginFeature$2$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/hiring/applicants/InstantMatchesWelcomeBottomSheetFragment;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantAutoRateGoodFitBottomSheetFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobCompanyUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingCompany;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="9a25192998f81867"></a>

## shouldShowGuestExperience

DEX: `classes3.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/growth/login/LoginIntentBundle;->shouldShowGuestExperience(Landroid/os/Bundle;)Z
```


<a id="5d403ad7d3a5d0e9"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/LoginPresenter$2;->onClick(Landroid/view/View;)V
```


<a id="cc3006a4d0e33161"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/LoginPresenter$5;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/groups/manageposts/GroupsSuggestedPostNudgeViewData;`, `Lcom/linkedin/android/growth/insightshub/InsightsHubCohortFooterViewData;`, `Lcom/linkedin/android/growth/launchpad/contextualLanding/ActionRecommendationCTAViewData;`, `Lcom/linkedin/android/growth/launchpad/contextualLanding/ActionRecommendationCohortFooterViewData;`, `Lcom/linkedin/android/growth/launchpad/contextualLanding/ActionRecommendationInfoBannerViewData;`, `Lcom/linkedin/android/growth/launchpad/contextualLanding/LaunchpadContextualLandingInvitationSentTopCardViewData;`, `Lcom/linkedin/android/growth/onboarding/jobintent/OnboardingJobIntentPresenter;`, `Lcom/linkedin/android/guide/GuidePromptInsightCardViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachActionDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachGenericAttachment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/DateInputType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingComponent$PrimaryActionResolutionResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingPrompt;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuidePromptInsightCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuidePromptRenderType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/tracking/PageKey;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCta;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadDismissDialog;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/ActionRecommendationCTA;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/CompanyOverflowAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/CtaAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/InfoBanner;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/MessageAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/PremiumUpsellAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingUserAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/CallToAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/Insight;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`. See the model inventory for field types.

<a id="97ea55e286d220e2"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/LoginRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;)V
```


<a id="3cbe11eefcfc64b8"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/LoginRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;)V
```


<a id="7480124e81945c31"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/LoginRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;I)V
```


<a id="c0c961f32418b05e"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/LoginRepository$1;-><init>(Lcom/linkedin/android/settings/GlobalAlertsRepository;Lcom/linkedin/android/datamanager/DataManager;)V
```


<a id="511372fb9a889ec3"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/growth/login/LoginRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `APP_ACTIVATION_ENCRYPTION`, `LAUNCH_ALERT`, `PROFILE_DASH_SELF_IDENTIFICATION`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/SuggestedRecipientList;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/alerts/fe/GlobalAlert;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/transactional-routing/deferreddeeplink`.

<a id="8228741022a0e467"></a>

## getDeferredDeepLink

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/login/LoginRepository;->getDeferredDeepLink()Landroidx/lifecycle/LiveData;
```


<a id="b0dff6c0fb57e595"></a>

## getTextWithHelpCenterLink

DEX: `classes3.dex`. Return: `android.text.SpannableString`.

```text
Lcom/linkedin/android/growth/login/LoginTextUtils;->getTextWithHelpCenterLink(Landroid/content/Context;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/infra/webviewer/WebRouterUtil;Lcom/linkedin/android/litrackinglib/metric/Tracker;)Landroid/text/SpannableString;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/111422`.

<a id="2dc095e0379c82ac"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/login/SSOFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `jobPosting` | `register:v6` | Unknown |
| `stepType` | `register:v4` | Unknown |

Persisted queries: `voyagerHiringDashJobPostingFlowEligibilities.5e3b318f87b3684e03211633810ab8ee`, `voyagerOnboardingDashOnboardingStep.4ec6f2236cda4c74e2fe6f2a9d674666`.
Response fields: `hiringDashJobPostingFlowEligibilitiesByCriteria`, `onboardingDashOnboardingStepByStepType`.
Model declarations: `Lcom/linkedin/android/growth/onboarding/OnboardingNavigationFeature$StepFetchingArguments;`, `Lcom/linkedin/android/hiring/instantmatches/JobInstantMatchesFeature;`, `Lcom/linkedin/android/media/pages/unifiedmediaeditor/preview/MediaEditorPreviewEnhanceRequest;`, `Lcom/linkedin/android/media/pages/unifiedmediaeditor/tools/EnhanceToolItem;`, `Lcom/linkedin/android/messaging/conversationsearch/MessagingSearchFeatureImpl;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobBudgetRecommendation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingFlowEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobDynamicUpsell;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingTypeaheadType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStep;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/realtime/ReactionOnCommentEvent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/mob/sso/you`.

<a id="5afacd8f3ff533c9"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/login/SSOFragment$2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/conversations/comments/action/CommentActionModel;`, `Lcom/linkedin/android/conversations/comments/action/CommentControlMenuOnClickListener;`, `Lcom/linkedin/android/events/detailpage/EventsActionButtonComponentViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventBroadcastTool;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/connect/ConnectAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/CompanyFollowingTrackingContextModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/FollowAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageViewSectionsShowcaseHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageViewSectionsUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentActor;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Commenter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/HideCommentAction;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`, `Lcom/linkedin/android/profile/toplevel/ViewModelCoreModule$UrnTrigger;`, `Lproto/sdui/actions/core/PresentationStyle;`. See the model inventory for field types.

<a id="5d2d17a2759864cd"></a>

## getGeoByIp

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/DashGeoRepository;->getGeoByIp(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="4609104c1845e25c"></a>

## onRealTimeResourceReceived

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/EmailRepository$$ExternalSyntheticLambda0;->onRealTimeResourceReceived(Lcom/linkedin/android/architecture/data/Resource;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="0acc63cad10000fd"></a>

## changeEmail

DEX: `classes3.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/growth/onboarding/EmailRepository;->changeEmail(Ljava/lang/String;Ljava/lang/String;)Landroidx/lifecycle/MutableLiveData;
```

Path/URL literals (presence does not prove endpoint use): `/psettings/email/change`.

<a id="c25949d1a0d32563"></a>

## getEmailToConfirm

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/EmailRepository;->getEmailToConfirm(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="c999f19f548951cd"></a>

## saveUserIntent

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/IntentDashRepositoryImpl;->saveUserIntent(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/goal/GoalState;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/goal/Goal$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/goal/Goal;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/goal/GoalState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/goal/GoalType;`. See the model inventory for field types.

<a id="0d8f59117856f040"></a>

## buildStepGraphQLLiveData

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/OnboardingDashRepositoryImpl;->buildStepGraphQLLiveData(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="35cebd7e3c0919a6"></a>

## fetchNextStep

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/OnboardingDashRepositoryImpl;->fetchNextStep(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `currentStepType` | `register:v4` | Unknown |
| `source` | `register:v5` | Unknown |

Persisted queries: `voyagerOnboardingDashOnboardingStep.3581b0019c89c339baed49687bc7686f`.
Response fields: `onboardingDashOnboardingStepByMemberAndCurrentStepType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStep;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="d09330588f009929"></a>

## markStepWithUserAction

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/OnboardingDashRepositoryImpl;->markStepWithUserAction(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingUserAction;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="b22a54b87df6ab3d"></a>

## getDeeplinkIntent

DEX: `classes3.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/growth/onboarding/OnboardingIntent;->getDeeplinkIntent(Landroid/content/Context;Landroidx/collection/ArrayMap;Ljava/lang/String;Lcom/linkedin/android/deeplink/routes/LinkingRoutes;Lcom/google/android/gms/common/internal/zzv;)Landroid/content/Intent;
```


<a id="7afb1c99554c915f"></a>

## confirmEmailWithChallenge

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/PostEmailConfirmationFeature;->confirmEmailWithChallenge()V
```

Path/URL literals (presence does not prove endpoint use): `/psettings/email/confirm/submit`.

<a id="c9f927f41ede9431"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/ProfileDashRepository$1;-><init>(Lcom/linkedin/android/growth/onboarding/ProfileDashRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="6de9da7d9f2aa4ac"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/growth/onboarding/ProfileDashRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `toString(field:Lcom/linkedin/android/growth/onboarding/ProfileDashRepository;->pemTracker Lcom/linkedin/android/pem/PemTracker;)` | Unknown |

Central routes: `PROFILE_DASH`.
Persisted queries: `voyagerIdentityDashProfiles.f3eabbfa5c523c4af4d29c7de3a4a33e`.
Response fields: `identityDashProfilesById`.
Model declarations: `Lcom/linkedin/android/growth/onboarding/ProfileDashRepository$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`. See the model inventory for field types.

<a id="1566608e57142969"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/ProfileDashRepository$3;-><init>(Lcom/linkedin/android/growth/onboarding/ProfileDashRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="b69b274cf4b6bc6a"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/growth/onboarding/ProfileDashRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/growth/onboarding/ProfileDashRepository$3;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="fda2580757dca166"></a>

## fetchProfileWithVersionTag

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/ProfileDashRepository;->fetchProfileWithVersionTag(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="5b01268e217ea730"></a>

## updateProfile

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/ProfileDashRepository;->updateProfile(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile$Builder;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="f7650d53105d6a82"></a>

## updateProfileWithSubResources

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/ProfileDashRepository;->updateProfileWithSubResources(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile$Builder;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Position;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Education;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="173509cc57c32ff0"></a>

## checkUnderage

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/growth/onboarding/UnderageRepository;->checkUnderage(Lcom/linkedin/android/pegasus/merged/gen/common/Date;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="df9f6f11afd4b022"></a>

## confirmEmailWithPinChallenge

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/emailconfirmation/OnboardingPinEmailConfirmationFeature;->confirmEmailWithPinChallenge()V
```

Path/URL literals (presence does not prove endpoint use): `/psettings/email/confirm/pin`.

<a id="d6108071898cbced"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/onboarding/interests/OnboardingInterestRecommendationsFragment$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `currentStepType` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;->INTEREST_RECOMMENDATIONS Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;` | Unknown |
| `userAction` | `register:v9` | Unknown |
| `formElementInputs` | `register:v0` | Unknown |

Persisted queries: `voyagerOnboardingDashOnboardingStep.8cd1d90faaf45241318026d5fdcbaa80`.
Response fields: `doMarkStepWithUserActionOnboardingDashOnboardingStep`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingUserAction;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="ee39f82e14a56e62"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/location/OnboardingGeoLocationFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileGeoLocation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStep;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/detail/OnboardingStepDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/detail/ProfileLocationDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="44270cfe152a4513"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToFeature$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToFeature$$ExternalSyntheticLambda1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/typeahead/TypeaheadType;`. See the model inventory for field types.

<a id="22467584a73c8a7f"></a>

## setPrefilledTypeaheadResult

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToFeature;->setPrefilledTypeaheadResult(Lcom/linkedin/android/pegasus/gen/voyager/typeahead/TypeaheadType;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToFeature$TypeaheadResults;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/IndustryV2$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/IndustryV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/StandardizedTitle$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TargetUrnUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel$Builder;`. See the model inventory for field types.

<a id="79d7137baf34d726"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToPresenter$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToChipViewData;`, `Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToJobAlertViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobSeekerPreference$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenCandidateVisibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingUserAction;`, `Lcom/linkedin/android/pegasus/gen/voyager/typeahead/TypeaheadType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/67405`.

<a id="a2b61b426748d134"></a>

## fetchProfile

DEX: `classes3.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/growth/onboarding/photo/OnboardingPhotoUploadFeature;->fetchProfile()Landroidx/lifecycle/MutableLiveData;
```


<a id="cb0ad75e31dad899"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingEducationFeature$$ExternalSyntheticLambda5;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingEducationFeature$$ExternalSyntheticLambda5;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="5bcf9c0ff96fd0b9"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionEducationFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="b23882474a2130f4"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionEducationFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStep;`. See the model inventory for field types.

<a id="c9a6641fd4391f83"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionFeature$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionFeature$$ExternalSyntheticLambda1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="b30adce2c97540e9"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionFeature$$ExternalSyntheticLambda3;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStep;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/detail/OnboardingStepDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/detail/ProfileEditDetail;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="c8fa06bcbd18bb8a"></a>

## fetchIndustryAndUpdateProfile

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionFeature;->fetchIndustryAndUpdateProfile(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile$Builder;)V
```

Model declarations: `Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionState;`. See the model inventory for field types.

<a id="0cb77c7dadffb2f0"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/growth/onboarding/reonboarding/ReonboardingGuidedProfileEditFeature$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="242cccde93e606ee"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/reonboarding/ReonboardingPositionConfirmationFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/profile/components/ProfileRepository;Lcom/linkedin/android/growth/onboarding/reonboarding/ReonboardingPositionConfirmationDetailsTransformer;Lcom/linkedin/android/infra/shared/MemberUtil;)V
```


<a id="b8a848a149b37705"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/segments/OnboardingOpenToBasicPresenter$onBind$1;->onClick(Landroid/view/View;)V
```


<a id="148f404885239522"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/segments/OnboardingOpenToJobAlertsPresenter;-><init>(Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/infra/presenter/PresenterFactory;Lcom/linkedin/android/infra/navigation/NavigationController;Lcom/linkedin/android/growth/onboarding/segments/OnboardingOpenToUtils;Lcom/linkedin/android/infra/shared/BannerUtil;Lcom/linkedin/android/infra/shared/BannerUtilBuilderFactory;Lcom/linkedin/android/infra/network/I18NManager;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/jobs/alerts`, `https://www.linkedin.com/jobs/preferences?viewType=SEEKING_PREFERENCES`, `https://www.linkedin.com/profile-opportunities/job-opportunities/edit?origin=CONFIRMATION_TOAST`.

<a id="ef2989ff738184a5"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/segments/OnboardingOpenToVisibilityPresenter;-><init>(Landroid/content/Context;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/infra/webviewer/WebRouterUtil;Lcom/linkedin/android/growth/onboarding/segments/OnboardingOpenToUtils;Lcom/linkedin/android/infra/shared/BannerUtil;Lcom/linkedin/android/infra/shared/BannerUtilBuilderFactory;Lcom/linkedin/android/infra/navigation/NavigationController;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/profile-opportunities/job-opportunities/edit?origin=CONFIRMATION_TOAST`.

<a id="2d36046727b0013e"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/onboarding/underage/OnboardingUnderageCheckPresenter$onBind$2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6854067`.

<a id="491c088f6d780753"></a>

## onCreateDialog

DEX: `classes3.dex`. Return: `android.app.Dialog`.

```text
Lcom/linkedin/android/growth/registration/LegalTextChooserDialogFragment;->onCreateDialog(Landroid/os/Bundle;)Landroid/app/Dialog;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/?trk=p_settings_helpcenter_globalnav_android`.

<a id="e25f6ae09342a22b"></a>

## onPrimaryCtaTapped

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/registration/join/splitform/EmailPasswordState;->onPrimaryCtaTapped(Lcom/linkedin/android/growth/registration/join/splitform/JoinSplitFormPresenter;)V
```


<a id="d5dcecf500375c4a"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/takeover/TakeoverManagerImpl;-><clinit>()V
```

Central routes: `EMAIL`, `MEMBER_EMAIL_ADDRESS`, `ONBOARDING_STEP_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadContext;`. See the model inventory for field types.

<a id="6ebb2c06bab92e89"></a>

## loadTakeovers

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/takeover/TakeoverManagerImpl;->loadTakeovers()V
```

Central routes: `MUX`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contacts/MemberEmailAddress;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadView;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/BooleanActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="7f685e68fba31284"></a>

## launch

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/growth/takeover/launchers/BouncedEmailTakeoverLauncher;->launch(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCard;)V
```

Central routes: `GROWTH_ONBOARDING_HANDLES_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/MemberHandle;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="6a9edf56df2b5129"></a>

## deepLinkEmailManagementController

DEX: `classes3.dex`. Return: `com.linkedin.android.ConfirmEmailAddress.DeepLinkEmailManagementController`.

```text
Lcom/linkedin/android/growth/utils/GrowthApplicationModule;->deepLinkEmailManagementController(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Landroid/content/Context;)Lcom/linkedin/android/ConfirmEmailAddress/DeepLinkEmailManagementController;
```


<a id="3ec358b3a4217b24"></a>

## emailManagementController

DEX: `classes3.dex`. Return: `com.linkedin.android.ConfirmEmailAddress.EmailManagementController`.

```text
Lcom/linkedin/android/growth/utils/GrowthApplicationModule;->emailManagementController(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Landroid/content/Context;)Lcom/linkedin/android/ConfirmEmailAddress/EmailManagementController;
```


<a id="056ba130b4143072"></a>

## pinEmailConfirmationController

DEX: `classes3.dex`. Return: `com.linkedin.android.ConfirmEmailAddress.PinEmailConfirmationController`.

```text
Lcom/linkedin/android/growth/utils/GrowthApplicationModule;->pinEmailConfirmationController(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Landroid/content/Context;)Lcom/linkedin/android/ConfirmEmailAddress/PinEmailConfirmationController;
```
