# premium: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [provideGpbCheckoutManager](#0773eac47936b742) | arg0: android.content.Context, arg1: com.linkedin.android.tracking.sensor.MetricsSensor, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: com.linkedin.android.pem.PemTracker, arg4: com.linkedin.android.litrackinglib.metric.Tracker |  |
| [onChanged](#030ac530c2a5a33e) | arg0: java.lang.Object |  |
| [onClick](#c4d15de4f7013847) | arg0: android.view.View |  |
| [onViewCreated](#ae22c7edfe259324) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [attachToGraphQLRequestBuilder](#e4770ebb105f53a3) | arg0: com.linkedin.android.pem.PemTracker, arg1: org.chromium.net.impl.zzdw, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg4: com.linkedin.android.premium.analytics.SurfaceType |  |
| [onViewCreated](#fefb30ac16a58e97) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onViewCreated](#f4e14e1cafa9a90d) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onChanged$com$linkedin$android$premium$uam$redeem$AtlasRedeemBaseFragment$$ExternalSyntheticLambda0](#5783258256dbe2ea) | arg0: java.lang.Object |  |
| [onChanged$com$linkedin$android$premium$uam$shared$PremiumGiftingCardPresenter$$ExternalSyntheticLambda7](#73141cc5714474ed) | arg0: java.lang.Object |  |
| [onChanged](#fb45f3d59087325c) | arg0: java.lang.Object |  |
| [downloadAnalyticsFile](#a7c997838fc73152) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.premium.analytics.AnalyticsViewModel, arg2: androidx.fragment.app.Fragment | voyagerPremiumDashAnalyticsExports.e8f689e14faa3c3f9be67c3a25b3dc8c |
| [<init>](#bdd1e03eb8067729) | arg0: com.linkedin.consistency.ConsistencyManager, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: com.linkedin.android.premium.analytics.entitylist.AnalyticsEntityListRepository, arg3: com.linkedin.android.premium.analytics.entitylist.AnalyticsEntityListItemTransformer, arg4: com.linkedin.android.premium.analytics.view.AnalyticsEmptyStateTransformer, arg5: com.linkedin.android.premium.analytics.view.AnalyticsErrorStateTransformer, arg6: com.linkedin.android.infra.accessibility.AccessibilityHelper, arg7: com.linkedin.android.infra.lix.LixHelper, arg8: java.lang.String |  |
| [fetchAnalyticsEntityPagedList](#abe0dd013a6d79f6) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.infra.paging.PagedConfig, arg2: com.linkedin.android.premium.analytics.SurfaceType, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.AnalyticsEntityUrnUnion, arg4: com.linkedin.android.search.filters.SearchFiltersMap, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.AnalyticsObjectSortingType, arg6: boolean |  |
| [apply](#1f82335476873717) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.CtaItem |  |
| [enableDevTools](#a3c6e4d8f31df543) |  |  |
| [<clinit>](#770254ee5bdc7021) |  |  |
| [<clinit>](#c6b59068b7e51bb1) |  | voyagerFeedDashPremiumTrendingUpdates.45b599c01fd6fea358a205f9261bfbc2, voyagerIdentityDashProfileCustomAction.1fc106ee9ddcc7bb333fc415a3d6f360, voyagerIdentityDashProfileGeneratedSuggestionViews.bb76beef20fb9c9de5b9b61ab7b9930c, voyagerIdentityDashProfileGeneratedSuggestions.81d856dda64e95d01874041c307b6538, voyagerIdentityDashProfiles.b783ff0e7780e5ff7608abf920d1b4fd, voyagerMessagingDashPremiumGenerativeAiFeedbackForms.5f77034a88b5050504ed0ac2be1478ef, voyagerPremiumDashAnalyticsCard.55aaebed94218775b9b8c6b361d8932a, voyagerPremiumDashAnalyticsCard.dedbcbc73e27d72d3147750223f1f527, voyagerPremiumDashAnalyticsCard.f3dddfc25b352dd980e22e64d4022357, voyagerPremiumDashAnalyticsExports.e8f689e14faa3c3f9be67c3a25b3dc8c, voyagerPremiumDashAnalyticsFilterClusters.baa484ae3ee3e5aa0ab9e6d8c2537f52, voyagerPremiumDashAnalyticsObject.32d40a64858790ae66a1131a85fc9dc0, voyagerPremiumDashAnalyticsView.5bc5f75cc0a06d43511900834cea30fe, voyagerPremiumDashAssessmentQuestions.f897e391a88e17246d792c28a5e45554, voyagerPremiumDashAssessments.072df865d807477f338ae2c17976d837, voyagerPremiumDashAssessments.19ddf97e2793aeeab618a7ff422bd3a1, voyagerPremiumDashAssessments.6ee77debc92744ac16e402ef05aa479d, voyagerPremiumDashBookingEventSetupViews.2f4637a710a43c460c91bdf385c00e4a, voyagerPremiumDashBookingEventSetupViews.3f31883d7a691fbd75f600af5dccce0c, voyagerPremiumDashBookingEventSetupViews.b2a08b52c64b0f7b4dd2693ae01c4417, voyagerPremiumDashCompanyInsightsCard.167a2cad03974f56b4279abec45a1700, voyagerPremiumDashCustomButtonFormViews.1acc0071c0a795b301d08c24767c1a3e, voyagerPremiumDashCustomButtonFormViews.5cd2bf1b442e967fd51b42d541a51630, voyagerPremiumDashCustomButtonFormViews.81b0571e5c2f8ff1a56aa6c2313bfeba, voyagerPremiumDashCustomButtonFormViews.d495186c0a2b560911e80c835e193ef1, voyagerPremiumDashCustomUpsellSlotContent.f3310d3407304a49bcbb41db49eb8516, voyagerPremiumDashFeatureAccess.f265e983295f783985c11ac56cee4671, voyagerPremiumDashFeatureAccess.f720cf4fe240cbdf1f614c0c3902ac2a, voyagerPremiumDashGAIMessages.7f9efe139e651f25dab465c37bd8cd71, voyagerPremiumDashGAIMessages.c4ef1379513f6d083861b107b0807367, voyagerPremiumDashGaiRealtimeDecoration.d0b574be78fbb615172064b40ded192a, voyagerPremiumDashInterviewPrepLearningContent.59310ba1ba1b7eb31f741a7c9a32e01c, voyagerPremiumDashInterviewPrepLearningContent.b26e479924f7bc94671be26a73e27ff6, voyagerPremiumDashInterviewPrepLearningContent.e1d9d61fb2d9b7f0c567907d9a514dd0, voyagerPremiumDashInterviewPrepReviewerRecommendations.a4dc93b8d29ba32f28be892a69a33273, voyagerPremiumDashInterviewPrepWelcomeModal.c7d09a987d6f0249061114e834423df3, voyagerPremiumDashMyPremiumFlow.7e69353ce5c5ee68484d2c7793a97de4, voyagerPremiumDashMyPremiumFlow.fa599ccfc8ac70d654716c8aaec90c24, voyagerPremiumDashPremiumCancelFlow.4c04887f53f1bca3360e87ffb1efccf3, voyagerPremiumDashPremiumCancelFlow.9ad4d7ac3787d7745c9b68f86db74a5b, voyagerPremiumDashPremiumCancellationFlow.fa2b7bbca01b5f4f14788d315bdf4011, voyagerPremiumDashPremiumCancellationReminderModal.4eee6b93f94aa2fa5ef63c7a5e7ad499, voyagerPremiumDashPremiumChooserFlow.233deab6253206eba49996e6d73f9107, voyagerPremiumDashPremiumChooserFlow.933a695e1deb695f31ad67123c29a84d, voyagerPremiumDashPremiumGAIFeedbackForms.82def31381c796b9518b70990f9ef0b1, voyagerPremiumDashPremiumPageHeaders.62b029b8ce30a19e3ee619c9ebaaa500, voyagerPremiumDashPremiumPlanCheckout.ef669e9c0efcc9e95172941baeeec865, voyagerPremiumDashPremiumRedeemFlow.4b19dbc51629424ffa00d7ed3ddc1191, voyagerPremiumDashPremiumRedeemFlow.611fa371a252840362d44f8f82dd2743, voyagerPremiumDashPremiumRedeemFlow.61f8759bdc1a357e1977c7d78c883368, voyagerPremiumDashPremiumRedeemFlow.846d59fe43390c7348c76cee3fd0142d, voyagerPremiumDashPremiumRedeemFlow.ed197437626ab49b0f9ab9e43f754dac, voyagerPremiumDashPremiumReferralsFlow.a8c7edd25547d84bb59fb04baabca7b6, voyagerPremiumDashPremiumSurveyFeedback.6cbf1c64854a9189d04924f3c8103d83, voyagerPremiumDashPremiumSurveyFlow.e70a82a3b3ae7113ab4e6fbcd6734dd8, voyagerPremiumDashPremiumWelcomeFlow.e3c3ad96c5acb33403166f916270998c, voyagerPremiumDashProfileKeySkills.a196661d879ca9c8f94dd0a7b2fcc728, voyagerPremiumDashQuestionResponses.5a45c0ba14b1815e23d4bca485bb4b75, voyagerPremiumDashQuestionResponses.6c159e37ea1c9f34e93e1e915ba083d2, voyagerPremiumDashQuestionResponses.73505588eb8ff842e4c3361d052f4342, voyagerPremiumDashRefinementOptionsModule.442291ba93c0386d4e6a16323b4b6ab2, voyagerPremiumDashUpsellSlotContent.2badee83def7ea0873b7444329a72d2c, voyagerPremiumDashUpsellSlotContent.66f2053aef7ff38e10f711bf79a2a981, voyagerPremiumDashUpsellSlotContent.97f8b341a6da9bb7e69f66138c58a696, voyagerPremiumDashUpsellSlotContent.b76bd778d2ea92bb66df522f5b232531, voyagerPremiumDashUpsellSlotContent.ea342117ee70d57b502758be055265dd |
| [<init>](#5b7f60c32c6b4287) |  |  |
| [premiumAnalyticsObjectByAnalyticsEntity](#ca5a4dbcd69cff13) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.AnalyticsEntityUrnUnionForInput, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.AnalyticsSurfaceType, arg2: java.lang.Integer, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.AnalyticsFilterQueryForInput, arg5: java.lang.Integer, arg6: java.lang.String, arg7: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.AnalyticsObjectSortingType | voyagerPremiumDashAnalyticsObject.0f008e2d8483842a2cb3e7b632517671 |
| [premiumAssessmentsById](#695d8c9821a7592d) | arg0: java.lang.String | voyagerPremiumDashAssessments.6ee77debc92744ac16e402ef05aa479d |
| [premiumDashCompanyInsightsCardByCompany](#bfab3bc6a2d6a55c) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.companyinsights.CompanyInsightsType, arg2: java.lang.Integer, arg3: java.lang.Integer | voyagerPremiumDashCompanyInsightsCard.167a2cad03974f56b4279abec45a1700 |
| [premiumInterviewPrepReviewerRecommendationsAll](#fb266bea6d4f6a9b) |  | voyagerPremiumDashInterviewPrepReviewerRecommendations.a4dc93b8d29ba32f28be892a69a33273 |
| [premiumUpsellSlotContentById](#b36ce98144cd384a) | arg0: java.lang.String | voyagerPremiumDashUpsellSlotContent.66f2053aef7ff38e10f711bf79a2a981 |
| [premiumUpsellSlotContentBySlotType](#39c2602e0bc0dde7) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.PremiumUpsellSlotType | voyagerPremiumDashUpsellSlotContent.2badee83def7ea0873b7444329a72d2c |
| [submitCancellationFlow](#0bc17d346f0d73b1) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.Urn | PREMIUM_CANCELLATION_FLOW |
| [submitFormResponse](#7cf08da9ecea68eb) | arg0: java.lang.String |  |
| [<init>](#3449726e82542b25) | arg0: com.linkedin.android.premium.uam.cancellation.PremiumCancellationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#91624478efb91dab) |  | voyagerPremiumDashPremiumCancelFlow.9ad4d7ac3787d7745c9b68f86db74a5b, voyagerPremiumDashPremiumCancellationFlow.fa2b7bbca01b5f4f14788d315bdf4011, voyagerPremiumDashPremiumCancellationReminderModal.4eee6b93f94aa2fa5ef63c7a5e7ad499 |
| [fetchCancelFlow](#0d3d7aed902073ef) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [invoke](#3232de2d29ed7f61) | arg0: java.lang.Object |  |
| [onEvent](#9aecee950c4238f0) | arg0: java.lang.Object |  |
| [trackAndDisplayErrorPage](#f6feb1b198d67214) | arg0: com.linkedin.android.datamanager.DataManagerException |  |
| [updateFlow](#9bad7dcb27100526) | arg0: com.linkedin.android.premium.uam.cancellation.configurable.PremiumCancelFlowContentViewData |  |
| [triggerChooserCheckout](#6ed3b1f16e43b451) | arg0: com.linkedin.android.premium.uam.chooser.ChooserCheckoutRequest |  |
| [onClick](#9ac0ba1f90545b45) | arg0: android.view.View |  |
| [trackErrorPage](#e0e193583ae092d2) | arg0: java.lang.Throwable, arg1: com.linkedin.android.pem.PemTracker, arg2: com.linkedin.android.infra.network.InternetConnectionMonitor, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String |  |
| [<init>](#8e38b0728dcc43c6) | arg0: com.linkedin.android.premium.uam.chooser.PremiumChooserFlowRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.util.List, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.PremiumSurveyFeedbackForInput, arg7: java.lang.String, arg8: boolean, arg9: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.TrackingContextForInput, arg10: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.AppStoreAccountInformationForInput, arg11: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.ChooserFlowUIType, arg12: com.linkedin.android.tracking.v2.event.PageInstance, arg13: org.chromium.net.impl.zzcv |  |
| [getDataManagerRequest](#9fc975afd2c07815) |  | voyagerPremiumDashPremiumChooserFlow.933a695e1deb695f31ad67123c29a84d |
| [<init>](#af20831dba9b2360) | arg0: com.linkedin.android.premium.uam.chooser.PremiumChooserFlowRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.ArrayList, arg4: java.lang.String, arg5: java.lang.String, arg6: java.util.ArrayList, arg7: java.lang.String, arg8: java.lang.String, arg9: java.util.ArrayList, arg10: java.lang.String, arg11: java.lang.String, arg12: boolean, arg13: com.linkedin.android.tracking.v2.event.PageInstance, arg14: int |  |
| [getDataManagerRequest](#95eca3ef989c3f79) |  | voyagerPremiumDashPremiumPlanCheckout.ef669e9c0efcc9e95172941baeeec865 |
| [fetchProducts](#c66dd8337a27141e) | arg0: java.lang.String, arg1: java.util.List, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.PremiumSurveyFeedbackForInput, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: org.chromium.net.impl.zzcv, arg7: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.TrackingContextForInput, arg8: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.AppStoreAccountInformationForInput, arg9: boolean, arg10: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.ChooserFlowUIType |  |
| [submitFormResponse](#95f327fd9e986c26) | arg0: java.util.ArrayList, arg1: long, arg2: int |  |
| [submitSurveyFeedback](#a1828036f91773eb) | arg0: long, arg1: boolean, arg2: java.util.List, arg3: int |  |
| [fetchChatAvailability](#39d572a06cab6d58) |  |  |
| [fixedParamsBuilder](#c703042233f82c95) | arg0: boolean |  |
| [onClick](#8b7cfd746256d3e4) | arg0: android.view.View |  |
| [onRefresh](#f08a4bb3693c8cb8) |  |  |
| [onChanged](#ac10a23d1639c3e9) | arg0: java.lang.Object |  |
| [<init>](#31592e7780cb1fc2) | arg0: com.linkedin.android.premium.uam.mypremium.AtlasMyPremiumRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [getDataManagerRequest](#bd45a52cec6d22e2) |  | voyagerPremiumDashMyPremiumFlow.7e69353ce5c5ee68484d2c7793a97de4, voyagerPremiumDashMyPremiumFlow.fa599ccfc8ac70d654716c8aaec90c24 |
| [fetchMyPremiumFlow](#540e8fb9c505f2c3) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [onChanged](#ff16d32ac2c8408a) | arg0: java.lang.Object |  |
| [createGiftingCoupon](#4de914d4783946f5) |  |  |
| [<init>](#459436220dc87087) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#6aa524292d20ee4e) |  | PREMIUM_DASH_GIFTING_COUPON_DATA |
| [invoke](#8633f50d869f843e) |  |  |
| [onLoadWithArgument](#dc6792d104cf43f5) | arg0: java.lang.Object |  |
| [triggerRedeemCheckout](#16ac40790fab3da5) | arg0: com.linkedin.android.premium.uam.redeem.RedeemCheckoutRequest |  |
| [onClick](#43ee1c25d51679c4) | arg0: android.view.View |  |
| [launchShareIntent](#3cc65aa0e585476b) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.gifting.PremiumCoupon |  |
| [partialUpdateDashAllowOpenProfile](#dad1fbf26e00c1eb) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: boolean | PRIVACY_SETTINGS |
| [partialUpdateDiscloseAsProfileViewrInfo](#6f3167f55c7fdc33) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.DiscloseAsProfileViewerInfo, arg1: com.linkedin.android.tracking.v2.event.PageInstance | PRIVACY_SETTINGS |
| [partialUpdatePagesAutoInvite](#18815fccc6b4f802) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: boolean |  |
| [onClick](#4ded583885eae9d5) | arg0: android.view.View |  |
| [findByCompany](#469da04d2efbae67) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: java.lang.String |  |
| [findByType](#04672957182787ca) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.FeatureAccessType, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [invoke](#e602b8777ab03662) | arg0: java.lang.Object |  |
| [<init>](#cda648af691560ae) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.premium.uam.webviewer.PremiumFeatureAccessRepository, arg3: com.linkedin.android.premium.uam.webviewer.PremiumUpsellWebViewerRepository, arg4: com.linkedin.android.premium.uam.webviewer.PremiumUpsellWebViewerFooterTransformer, arg5: android.os.Bundle, arg6: com.linkedin.android.infra.shared.MemberUtil | voyagerIdentityDashProfileCustomAction.1fc106ee9ddcc7bb333fc415a3d6f360 |
| [onReceivedHttpSSLError](#3969902efd3a8b4b) | arg0: android.webkit.SslErrorHandler |  |
| [intercept](#19f8b893a20b60ba) | arg0: com.linkedin.android.webrouter.core.CurrentActivityGetter, arg1: com.linkedin.android.webrouter.core.Request |  |
| [fetchUpsellCardByPage](#0fc84faff6b2a5b0) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [invoke](#4943a1b7369fd819) | arg0: java.lang.Object |  |
| [onLoadWithArgument](#fb598b77a43bcf1a) | arg0: java.lang.Object |  |
| [onLoadWithArgument](#e437c872dfa7113e) | arg0: java.lang.Object |  |
| [<clinit>](#793caaa0257cf101) |  |  |
| [getDataBinder](#8b3d5994e7a758de) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#d86f5bf4637726a1) |  |  |
| [getDataBinder](#1b47f45614f6ac4e) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [realtimeGraphQLHeaderProvider](#d706da74d5ed3eae) |  |  |
| [<init>](#ad975bbfd3020370) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String, arg5: int |  |
| [<init>](#174d65b854e2773d) | arg0: com.linkedin.android.premium.value.NotificationSettingsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: org.json.JSONObject |  |
| [getDataManagerRequest](#17fbd7ffa5bd20d0) |  | NOTIFICATION_EDGE_SETTING, NOTIFICATION_SETTINGS_DASH, ORGANIZATION_DASH_ORGANIZATIONAL_PAGE_FOLLOW |
| [partialUpdateSetting](#19418e67fa75be8c) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: boolean |  |
| [partialUpdateSettingGroup](#8965727ce10485d3) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: boolean | PREMIUM_NOTIFICATION_SETTING_GROUPS |
| [submitForm](#6f0a15c90e50c6f7) | arg0: com.linkedin.android.premium.value.business.bookingEvent.BookingEventSetupViewData, arg1: com.linkedin.android.forms.FormsFeature, arg2: com.linkedin.android.premium.value.business.bookingEvent.BookingEventSetupViewFeature, arg3: com.linkedin.android.premium.view.databinding.BookingEventSetupFragmentBinding, arg4: java.lang.String |  |
| [<init>](#2e4a44cd68a56d81) | arg0: com.linkedin.android.premium.value.business.bookingEvent.BookingEventSetupRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: int |  |
| [getDataManagerRequest](#da8d4dc7370216b4) |  | voyagerPremiumDashBookingEventSetupViews.2f4637a710a43c460c91bdf385c00e4a, voyagerPremiumDashBookingEventSetupViews.b2a08b52c64b0f7b4dd2693ae01c4417 |
| [invoke](#7bc590e9e08bebf4) |  |  |
| [access$handleErrorStatus](#7a2df613e4f5ea80) | arg0: com.linkedin.android.premium.value.business.customButton.PremiumCustomButtonFormActions, arg1: com.linkedin.android.architecture.data.Resource |  |
| [onLoadWithArgument](#6d46a9ad0e7a01ea) | arg0: java.lang.Object |  |
| [postFormResponse](#ace5370d91ba893f) | arg0: java.util.AbstractList |  |
| [<init>](#29cb1e0fc6985430) | arg0: com.linkedin.android.premium.value.business.customButton.PremiumCustomButtonFormRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: int |  |
| [getDataManagerRequest](#0db07635bf54b51a) |  | voyagerPremiumDashCustomButtonFormViews.1acc0071c0a795b301d08c24767c1a3e, voyagerPremiumDashCustomButtonFormViews.d495186c0a2b560911e80c835e193ef1 |
| [submitFeaturedResponse](#1ebc2e66466e6164) | arg0: com.linkedin.android.premium.value.business.generatedSuggestion.ProfileGeneratedSuggestionFeature, arg1: com.linkedin.android.infra.di.util.Reference, arg2: androidx.databinding.ObservableField, arg3: com.linkedin.android.premium.view.databinding.ProfileGeneratedSuggestionProfileEnhancingStepBindingImpl, arg4: androidx.databinding.ObservableField, arg5: com.linkedin.android.premium.value.business.generatedSuggestion.view.ProfileEnhancingStepViewData |  |
| [onLoadWithArgument](#1d41d23f6fa33812) | arg0: java.lang.Object |  |
| [onBind](#9af0a5f7484f2145) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [fetchPremiumGAIQueryContextBasedMessage](#5d27346f4e9d3146) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.premium.PremiumGAIMessageQueryContextForInput, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: boolean | voyagerPremiumDashGAIMessages.7f9efe139e651f25dab465c37bd8cd71 |
| [fetchGenerativeAISurvey](#d7d54d11c10eac83) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.PremiumGenerativeAiFeedbackType, arg1: com.linkedin.gen.avro2pegasus.events.common.messaging.partner.PremiumGeneratedContentType, arg2: java.lang.String, arg3: com.linkedin.android.premium.value.generativeAI.PremiumGenerativeAIProductType | voyagerMessagingDashPremiumGenerativeAiFeedbackForms.5f77034a88b5050504ed0ac2be1478ef |
| [collect](#9c8ba33b21082943) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [onViewCreated](#d83a4f831306cbb2) | arg0: android.view.View, arg1: android.os.Bundle | voyagerPremiumDashPremiumGAIFeedbackForms.82def31381c796b9518b70990f9ef0b1 |
| [apply](#ca3955574ca4cd6d) | arg0: com.linkedin.android.datamanager.DataManagerException |  |
| [apply](#ab763d188458d61c) | arg0: java.lang.Object |  |
| [<init>](#c1996ea5fb5989e9) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg2: com.linkedin.android.landingpages.LandingPagesRepository, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#39848994bb27a633) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#bf4f88ce661b7b5c) | arg0: com.linkedin.android.pages.admin.shareActor.OrganizationActorRepository, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationPermissionsForInput, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationalPagePermissionsForInput, arg5: java.util.Map, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#cd46734f56da3833) | arg0: com.linkedin.android.premium.value.interviewhub.AssessmentsRepository, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#c4f603d068ae6111) | arg0: com.linkedin.android.publishing.reader.ArticleReaderRepository$FirstPartyArticleCarouselArgs, arg1: com.linkedin.android.publishing.reader.ArticleReaderRepositoryImpl, arg2: java.lang.String, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getAggregateRequestBuilder](#1991751c51aa0de0) |  | MUX |
| [parseAggregateResponse](#20cdcf7dd9370967) | arg0: java.util.Map |  |
| [<init>](#6977ad2d8db06321) | arg0: com.linkedin.android.premium.value.interviewhub.QuestionResponsesRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#a9b9b95796f54d61) | arg0: com.linkedin.android.premium.value.interviewhub.QuestionResponsesRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#33ad4af1434ebcee) | arg0: com.linkedin.android.premium.value.interviewhub.QuestionResponsesRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [getDataManagerRequest](#09cceaca300ccecc) |  | voyagerPremiumDashQuestionResponses.5a45c0ba14b1815e23d4bca485bb4b75, voyagerPremiumDashQuestionResponses.6c159e37ea1c9f34e93e1e915ba083d2, voyagerPremiumDashQuestionResponses.73505588eb8ff842e4c3361d052f4342 |
| [<init>](#b4c475503bdbe253) | arg0: com.linkedin.android.premium.value.interviewhub.QuestionResponsesRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#486b586fa4278bf7) |  |  |
| [buildQuestionResponseUrl](#0a8b05b51b136ad2) | arg0: java.lang.String | PREMIUM_DASH_QUESTION_RESPONSES |
| [onViewCreated](#b157d46c2e0b0ae9) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [createNewQuestionResponse](#3b56f02942451eeb) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.assessments.QuestionResponse |  |
| [partialUpdateQuestionResponse](#f8289599f4ffab37) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.assessments.QuestionResponse, arg1: java.lang.String, arg2: org.json.JSONObject, arg3: boolean |  |
| [processSuccessResponse](#9b711f6117112e13) | arg0: com.linkedin.semaphore.client.android.ReportEntityResponse, arg1: com.linkedin.semaphore.client.android.ReportEntityRequest |  |
| [onChanged](#09d1541a5e54ec26) | arg0: java.lang.Object |  |
| [onChanged](#29502b858c4e2a2e) | arg0: java.lang.Object |  |
| [fetchFilters](#ae2b83eb0dddd41a) | arg0: com.linkedin.android.search.filters.SearchFiltersMap |  |
| [getGraphQLRequestBuilder$1](#b2d7416e9a4d0dff) | arg0: int, arg1: int, arg2: java.lang.String | voyagerFeedDashPremiumTrendingUpdates.45b599c01fd6fea358a205f9261bfbc2 |
| [<clinit>](#71a883de0628822d) |  |  |
| [getDataBinder](#fc0b5140dd0ef691) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#9909b90e128ee4e6) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |
| [internalGetViewDataBinding0$14](#bd8be6483d63be63) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding1$14](#b513926730e43f14) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding2$7](#7050152b64615212) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding3$5](#5be01f966e0c23ef) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding4$4](#0ca33026997c6d83) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [<clinit>](#9d7f29c865a67a07) |  |  |
| [getDataBinder](#7e1e95f5e5b941ef) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="0773eac47936b742"></a>

## provideGpbCheckoutManager

DEX: `classes4.dex`. Return: `com.linkedin.android.paymentslibrary.gpb.GpbCheckoutManager`.

```text
Lcom/linkedin/android/premium/GpbApplicationModule$Fakeable;->provideGpbCheckoutManager(Landroid/content/Context;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/litrackinglib/metric/Tracker;)Lcom/linkedin/android/paymentslibrary/gpb/GpbCheckoutManager;
```


<a id="030ac530c2a5a33e"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsFragment$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/View;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchFilterCluster;`, `Lcom/linkedin/android/premium/analytics/view/FilterClusterViewData;`. See the model inventory for field types.

<a id="c4d15de4f7013847"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsFragment$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/EntityLockupViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Dropdown;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/HeaderActionUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/GPBPurchaseDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/PremiumPlanPriceDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;`, `Lcom/linkedin/android/premium/analytics/entitylist/EntityListItemPresenter;`, `Lcom/linkedin/android/premium/analytics/view/AnalyticsDropdownViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/ask/cp-master`.

<a id="ae22c7edfe259324"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/premium/analytics/AnalyticsBundleBuilder;`, `Lcom/linkedin/android/premium/analytics/AnalyticsFragment;`. See the model inventory for field types.

<a id="e4770ebb105f53a3"></a>

## attachToGraphQLRequestBuilder

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsPemUtils;->attachToGraphQLRequestBuilder(Lcom/linkedin/android/pem/PemTracker;Lorg/chromium/net/impl/zzdw;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/premium/analytics/SurfaceType;)V
```


<a id="fefb30ac16a58e97"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsShowAllFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/premium/analytics/AnalyticsShowAllBundleBuilder;`, `Lcom/linkedin/android/premium/analytics/AnalyticsShowAllFragment;`. See the model inventory for field types.

<a id="f4e14e1cafa9a90d"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsViewAllFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="5783258256dbe2ea"></a>

## onChanged$com$linkedin$android$premium$uam$redeem$AtlasRedeemBaseFragment$$ExternalSyntheticLambda0

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsViewModel$$ExternalSyntheticLambda0;->onChanged$com$linkedin$android$premium$uam$redeem$AtlasRedeemBaseFragment$$ExternalSyntheticLambda0(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/redeem/PremiumRedeemFlow;`. See the model inventory for field types.

<a id="73141cc5714474ed"></a>

## onChanged$com$linkedin$android$premium$uam$shared$PremiumGiftingCardPresenter$$ExternalSyntheticLambda7

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsViewModel$$ExternalSyntheticLambda0;->onChanged$com$linkedin$android$premium$uam$shared$PremiumGiftingCardPresenter$$ExternalSyntheticLambda7(Ljava/lang/Object;)V
```


<a id="fb45f3d59087325c"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/AnalyticsViewModel$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pages/organization/PagesAcceptInviteFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/ActionDataUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/BarChartModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/ComponentUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/CtaItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Dropdown;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/DropdownItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Header;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/ShowPopoverAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/DiscloseAsProfileViewerInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PrivacySettings;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/CustomAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/FlowTrackingCommonHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancellationFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancellationFlowCardType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/FollowingInfo$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/FollowingInfo;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/FollowingType;`, `Lcom/linkedin/android/premium/analytics/view/FilterClusterViewData;`, `Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationCardViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/mypreferences/m/profile-viewing-options`, `/psettings/profile-visibility`, `https://www.linkedin.com/pageNotFound`.

<a id="a7c997838fc73152"></a>

## downloadAnalyticsFile

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/common/AnalyticsExportsDownloader;->downloadAnalyticsFile(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/premium/analytics/AnalyticsViewModel;Landroidx/fragment/app/Fragment;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `analyticsViewUrn` | `toString(register:v12)` | Unknown |
| `query` | `register:v0` | Unknown |

Persisted queries: `voyagerPremiumDashAnalyticsExports.e8f689e14faa3c3f9be67c3a25b3dc8c`.
Response fields: `premiumDashAnalyticsExportsByAnalyticsView`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsExportDetails;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="bdd1e03eb8067729"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/analytics/entitylist/AnalyticsEntityListFeatureImpl;-><init>(Lcom/linkedin/consistency/ConsistencyManager;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/premium/analytics/entitylist/AnalyticsEntityListRepository;Lcom/linkedin/android/premium/analytics/entitylist/AnalyticsEntityListItemTransformer;Lcom/linkedin/android/premium/analytics/view/AnalyticsEmptyStateTransformer;Lcom/linkedin/android/premium/analytics/view/AnalyticsErrorStateTransformer;Lcom/linkedin/android/infra/accessibility/AccessibilityHelper;Lcom/linkedin/android/infra/lix/LixHelper;Ljava/lang/String;)V
```


<a id="abe0dd013a6d79f6"></a>

## fetchAnalyticsEntityPagedList

DEX: `classes4.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/premium/analytics/entitylist/AnalyticsEntityListRepository;->fetchAnalyticsEntityPagedList(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/paging/PagedConfig;Lcom/linkedin/android/premium/analytics/SurfaceType;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnion;Lcom/linkedin/android/search/filters/SearchFiltersMap;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsObjectSortingType;Z)Landroidx/lifecycle/MutableLiveData;
```


<a id="1f82335476873717"></a>

## apply

DEX: `classes6.dex`. Return: `com.linkedin.android.premium.analytics.view.AnalyticsCardFooterViewData`.

```text
Lcom/linkedin/android/premium/analytics/view/AnalyticsCardFooterTransformer;->apply(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/CtaItem;)Lcom/linkedin/android/premium/analytics/view/AnalyticsCardFooterViewData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/ActionDataUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/CtaItem;`. See the model inventory for field types.

<a id="a3c6e4d8f31df543"></a>

## enableDevTools

DEX: `classes6.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/premium/common/PremiumDevSettingsFragment;->enableDevTools()Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotType;`, `Lcom/linkedin/android/pegasus/gen/voyager/premium/PremiumProductFamily;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.google.com`.

<a id="770254ee5bdc7021"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/common/PremiumTracking;-><clinit>()V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/premium/PremiumProductFamily;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://help.linkedin.com/app/answers/detail/a_id/50/ft/eng`, `https://www.linkedin.com/legal/pop/pop_refund_policy`, `https://www.linkedin.com/legal/pop/terms-for-paid-services#premium-subscriptions`, `https://www.linkedin.com/legal/user-agreement`.

<a id="c6b59068b7e51bb1"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerFeedDashPremiumTrendingUpdates.45b599c01fd6fea358a205f9261bfbc2`, `voyagerIdentityDashProfileCustomAction.1fc106ee9ddcc7bb333fc415a3d6f360`, `voyagerIdentityDashProfileGeneratedSuggestionViews.bb76beef20fb9c9de5b9b61ab7b9930c`, `voyagerIdentityDashProfileGeneratedSuggestions.81d856dda64e95d01874041c307b6538`, `voyagerIdentityDashProfiles.b783ff0e7780e5ff7608abf920d1b4fd`, `voyagerMessagingDashPremiumGenerativeAiFeedbackForms.5f77034a88b5050504ed0ac2be1478ef`, `voyagerPremiumDashAnalyticsCard.55aaebed94218775b9b8c6b361d8932a`, `voyagerPremiumDashAnalyticsCard.dedbcbc73e27d72d3147750223f1f527`, `voyagerPremiumDashAnalyticsCard.f3dddfc25b352dd980e22e64d4022357`, `voyagerPremiumDashAnalyticsExports.e8f689e14faa3c3f9be67c3a25b3dc8c`, `voyagerPremiumDashAnalyticsFilterClusters.baa484ae3ee3e5aa0ab9e6d8c2537f52`, `voyagerPremiumDashAnalyticsObject.32d40a64858790ae66a1131a85fc9dc0`, `voyagerPremiumDashAnalyticsView.5bc5f75cc0a06d43511900834cea30fe`, `voyagerPremiumDashAssessmentQuestions.f897e391a88e17246d792c28a5e45554`, `voyagerPremiumDashAssessments.072df865d807477f338ae2c17976d837`, `voyagerPremiumDashAssessments.19ddf97e2793aeeab618a7ff422bd3a1`, `voyagerPremiumDashAssessments.6ee77debc92744ac16e402ef05aa479d`, `voyagerPremiumDashBookingEventSetupViews.2f4637a710a43c460c91bdf385c00e4a`, `voyagerPremiumDashBookingEventSetupViews.3f31883d7a691fbd75f600af5dccce0c`, `voyagerPremiumDashBookingEventSetupViews.b2a08b52c64b0f7b4dd2693ae01c4417`, `voyagerPremiumDashCompanyInsightsCard.167a2cad03974f56b4279abec45a1700`, `voyagerPremiumDashCustomButtonFormViews.1acc0071c0a795b301d08c24767c1a3e`, `voyagerPremiumDashCustomButtonFormViews.5cd2bf1b442e967fd51b42d541a51630`, `voyagerPremiumDashCustomButtonFormViews.81b0571e5c2f8ff1a56aa6c2313bfeba`, `voyagerPremiumDashCustomButtonFormViews.d495186c0a2b560911e80c835e193ef1`, `voyagerPremiumDashCustomUpsellSlotContent.f3310d3407304a49bcbb41db49eb8516`, `voyagerPremiumDashFeatureAccess.f265e983295f783985c11ac56cee4671`, `voyagerPremiumDashFeatureAccess.f720cf4fe240cbdf1f614c0c3902ac2a`, `voyagerPremiumDashGAIMessages.7f9efe139e651f25dab465c37bd8cd71`, `voyagerPremiumDashGAIMessages.c4ef1379513f6d083861b107b0807367`, `voyagerPremiumDashGaiRealtimeDecoration.d0b574be78fbb615172064b40ded192a`, `voyagerPremiumDashInterviewPrepLearningContent.59310ba1ba1b7eb31f741a7c9a32e01c`, `voyagerPremiumDashInterviewPrepLearningContent.b26e479924f7bc94671be26a73e27ff6`, `voyagerPremiumDashInterviewPrepLearningContent.e1d9d61fb2d9b7f0c567907d9a514dd0`, `voyagerPremiumDashInterviewPrepReviewerRecommendations.a4dc93b8d29ba32f28be892a69a33273`, `voyagerPremiumDashInterviewPrepWelcomeModal.c7d09a987d6f0249061114e834423df3`, `voyagerPremiumDashMyPremiumFlow.7e69353ce5c5ee68484d2c7793a97de4`, `voyagerPremiumDashMyPremiumFlow.fa599ccfc8ac70d654716c8aaec90c24`, `voyagerPremiumDashPremiumCancelFlow.4c04887f53f1bca3360e87ffb1efccf3`, `voyagerPremiumDashPremiumCancelFlow.9ad4d7ac3787d7745c9b68f86db74a5b`, `voyagerPremiumDashPremiumCancellationFlow.fa2b7bbca01b5f4f14788d315bdf4011`, `voyagerPremiumDashPremiumCancellationReminderModal.4eee6b93f94aa2fa5ef63c7a5e7ad499`, `voyagerPremiumDashPremiumChooserFlow.233deab6253206eba49996e6d73f9107`, `voyagerPremiumDashPremiumChooserFlow.933a695e1deb695f31ad67123c29a84d`, `voyagerPremiumDashPremiumGAIFeedbackForms.82def31381c796b9518b70990f9ef0b1`, `voyagerPremiumDashPremiumPageHeaders.62b029b8ce30a19e3ee619c9ebaaa500`, `voyagerPremiumDashPremiumPlanCheckout.ef669e9c0efcc9e95172941baeeec865`, `voyagerPremiumDashPremiumRedeemFlow.4b19dbc51629424ffa00d7ed3ddc1191`, `voyagerPremiumDashPremiumRedeemFlow.611fa371a252840362d44f8f82dd2743`, `voyagerPremiumDashPremiumRedeemFlow.61f8759bdc1a357e1977c7d78c883368`, `voyagerPremiumDashPremiumRedeemFlow.846d59fe43390c7348c76cee3fd0142d`, `voyagerPremiumDashPremiumRedeemFlow.ed197437626ab49b0f9ab9e43f754dac`, `voyagerPremiumDashPremiumReferralsFlow.a8c7edd25547d84bb59fb04baabca7b6`, `voyagerPremiumDashPremiumSurveyFeedback.6cbf1c64854a9189d04924f3c8103d83`, `voyagerPremiumDashPremiumSurveyFlow.e70a82a3b3ae7113ab4e6fbcd6734dd8`, `voyagerPremiumDashPremiumWelcomeFlow.e3c3ad96c5acb33403166f916270998c`, `voyagerPremiumDashProfileKeySkills.a196661d879ca9c8f94dd0a7b2fcc728`, `voyagerPremiumDashQuestionResponses.5a45c0ba14b1815e23d4bca485bb4b75`, `voyagerPremiumDashQuestionResponses.6c159e37ea1c9f34e93e1e915ba083d2`, `voyagerPremiumDashQuestionResponses.73505588eb8ff842e4c3361d052f4342`, `voyagerPremiumDashRefinementOptionsModule.442291ba93c0386d4e6a16323b4b6ab2`, `voyagerPremiumDashUpsellSlotContent.2badee83def7ea0873b7444329a72d2c`, `voyagerPremiumDashUpsellSlotContent.66f2053aef7ff38e10f711bf79a2a981`, `voyagerPremiumDashUpsellSlotContent.97f8b341a6da9bb7e69f66138c58a696`, `voyagerPremiumDashUpsellSlotContent.b76bd778d2ea92bb66df522f5b232531`, `voyagerPremiumDashUpsellSlotContent.ea342117ee70d57b502758be055265dd`.

<a id="5b7f60c32c6b4287"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;-><init>()V
```


<a id="ca5a4dbcd69cff13"></a>

## premiumAnalyticsObjectByAnalyticsEntity

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;->premiumAnalyticsObjectByAnalyticsEntity(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnionForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsSurfaceType;Ljava/lang/Integer;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsFilterQueryForInput;Ljava/lang/Integer;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsObjectSortingType;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `analyticsEntityUrn` | `parameter:arg0` | Unknown |
| `surfaceType` | `parameter:arg1` | Unknown |
| `count` | `parameter:arg2` | Unknown |
| `paginationToken` | `register:v6` | Unknown |
| `query` | `register:v7` | Unknown |
| `start` | `register:v8` | Unknown |
| `listId` | `register:v9` | Unknown |
| `sortingType` | `register:v10` | Unknown |

Persisted queries: `voyagerPremiumDashAnalyticsObject.0f008e2d8483842a2cb3e7b632517671`.
Response fields: `premiumDashAnalyticsObjectByAnalyticsEntity`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsObject;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsObjectCollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="695d8c9821a7592d"></a>

## premiumAssessmentsById

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;->premiumAssessmentsById(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `assessmentUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerPremiumDashAssessments.6ee77debc92744ac16e402ef05aa479d`.
Response fields: `premiumDashAssessmentsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/Assessment;`. See the model inventory for field types.

<a id="bfab3bc6a2d6a55c"></a>

## premiumDashCompanyInsightsCardByCompany

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;->premiumDashCompanyInsightsCardByCompany(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/companyinsights/CompanyInsightsType;Ljava/lang/Integer;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `company` | `parameter:arg0` | Unknown |
| `companyInsightsType` | `register:v4` | Unknown |
| `count` | `register:v5` | Unknown |
| `start` | `register:v6` | Unknown |

Persisted queries: `voyagerPremiumDashCompanyInsightsCard.167a2cad03974f56b4279abec45a1700`.
Response fields: `premiumDashCompanyInsightsCardByCompany`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/companyinsights/CompanyInsightsCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/companyinsights/CompanyInsightsCardCollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="fb266bea6d4f6a9b"></a>

## premiumInterviewPrepReviewerRecommendationsAll

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;->premiumInterviewPrepReviewerRecommendationsAll()Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Persisted queries: `voyagerPremiumDashInterviewPrepReviewerRecommendations.a4dc93b8d29ba32f28be892a69a33273`.
Response fields: `premiumDashInterviewPrepReviewerRecommendationsAll`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/ReviewerRecommendation;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="b36ce98144cd384a"></a>

## premiumUpsellSlotContentById

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;->premiumUpsellSlotContentById(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `slotUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerPremiumDashUpsellSlotContent.66f2053aef7ff38e10f711bf79a2a981`.
Response fields: `premiumDashUpsellSlotContentById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`. See the model inventory for field types.

<a id="39c2602e0bc0dde7"></a>

## premiumUpsellSlotContentBySlotType

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;->premiumUpsellSlotContentBySlotType(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotType;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `slotType` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerPremiumDashUpsellSlotContent.2badee83def7ea0873b7444329a72d2c`.
Response fields: `premiumDashUpsellSlotContentBySlotType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="0bc17d346f0d73b1"></a>

## submitCancellationFlow

DEX: `classes6.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationFeature;->submitCancellationFlow(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/MutableLiveData;
```

Central routes: `PREMIUM_CANCELLATION_FLOW`.

<a id="7cf08da9ecea68eb"></a>

## submitFormResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationFeature;->submitFormResponse(Ljava/lang/String;)V
```


<a id="3449726e82542b25"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationRepository$1;-><init>(Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="91624478efb91dab"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerPremiumDashPremiumCancelFlow.9ad4d7ac3787d7745c9b68f86db74a5b`, `voyagerPremiumDashPremiumCancellationFlow.fa2b7bbca01b5f4f14788d315bdf4011`, `voyagerPremiumDashPremiumCancellationReminderModal.4eee6b93f94aa2fa5ef63c7a5e7ad499`.
Response fields: `premiumDashPremiumCancelFlowAll`, `premiumDashPremiumCancellationFlowAll`, `premiumDashPremiumCancellationReminderModal`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancelFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancellationFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancellationReminderModal;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationRepository$1;`. See the model inventory for field types.

<a id="0d3d7aed902073ef"></a>

## fetchCancelFlow

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationRepository;->fetchCancelFlow(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="3232de2d29ed7f61"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumConfigurableCancelFragment$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancelFlowTrackingCommonHeader;`, `Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumCancelFlowContentViewData;`, `Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumCancelFlowViewData;`. See the model inventory for field types.

<a id="9aecee950c4238f0"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumConfigurableCancelFragment$submitCancellation$1;->onEvent(Ljava/lang/Object;)Z
```


<a id="f6feb1b198d67214"></a>

## trackAndDisplayErrorPage

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumConfigurableCancelFragment;->trackAndDisplayErrorPage(Lcom/linkedin/android/datamanager/DataManagerException;)V
```


<a id="9bad7dcb27100526"></a>

## updateFlow

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumConfigurableCancelFragment;->updateFlow(Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumCancelFlowContentViewData;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancelFlowContextForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancelFlowStepStyle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancelFlowTrackingCommonHeader;`, `Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumCancelFlowContentViewData;`, `Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumCancelFlowStepViewData;`. See the model inventory for field types.

<a id="6ed3b1f16e43b451"></a>

## triggerChooserCheckout

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/chooser/ChooserFlowFeature;->triggerChooserCheckout(Lcom/linkedin/android/premium/uam/chooser/ChooserCheckoutRequest;)V
```

Model declarations: `Lcom/linkedin/android/premium/uam/chooser/ChooserCheckoutRequest;`. See the model inventory for field types.

<a id="9ac0ba1f90545b45"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/chooser/ChooserFlowFragment$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/DiscloseAsProfileViewerInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PremiumPageSettings$Builder;`, `Lcom/linkedin/android/premium/uam/welcomeflow/atlas/AtlasWelcomeFlowFeature;`. See the model inventory for field types.

<a id="e0e193583ae092d2"></a>

## trackErrorPage

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/chooser/PemErrorTrackingUtil;->trackErrorPage(Ljava/lang/Throwable;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/infra/network/InternetConnectionMonitor;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="8e38b0728dcc43c6"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$1;-><init>(Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumSurveyFeedbackForInput;Ljava/lang/String;ZLcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/TrackingContextForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/AppStoreAccountInformationForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/ChooserFlowUIType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/chromium/net/impl/zzcv;)V
```


<a id="9fc975afd2c07815"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `referenceId` | `register:v7` | Unknown |
| `surveyId` | `register:v3` | Unknown |
| `surveyQuestionAnswers` | `register:v4` | Unknown |
| `surveyFeedback` | `register:v3` | Unknown |
| `utype` | `register:v3` | Unknown |
| `isSS` | `register:v5` | Unknown |
| `trackingContext` | `register:v3` | Unknown |
| `appStoreAccountInformation` | `register:v3` | Unknown |
| `uiType` | `register:v3` | Unknown |

Persisted queries: `voyagerPremiumDashPremiumChooserFlow.933a695e1deb695f31ad67123c29a84d`.
Response fields: `premiumDashPremiumChooserFlowByFindBySurvey`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/PremiumChooserFlow;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$1;`. See the model inventory for field types.

<a id="af20831dba9b2360"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$3;-><init>(Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/ArrayList;Ljava/lang/String;Ljava/lang/String;Ljava/util/ArrayList;Ljava/lang/String;Ljava/lang/String;Ljava/util/ArrayList;Ljava/lang/String;Ljava/lang/String;ZLcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="95eca3ef989c3f79"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `planDurations` | `field:Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$3;->val$planDurations Ljava/util/ArrayList;` | Unknown |
| `product` | `field:Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$3;->val$productUrn Ljava/lang/String;` | Unknown |
| `selectedDuration` | `field:Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$3;->val$selectedDuration Ljava/lang/String;` | Unknown |
| `validationSignatures` | `field:Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$3;->val$validationSignatures Ljava/util/ArrayList;` | Unknown |
| `companyUrn` | `register:v2` | Unknown |
| `currency` | `register:v6` | Unknown |
| `offers` | `field:Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository$3;->val$offers Ljava/util/ArrayList;` | Unknown |
| `quantity` | `register:v3` | Unknown |
| `referenceId` | `register:v3` | Unknown |
| `upsellOrderOrigin` | `register:v3` | Unknown |
| `isSS` | `register:v4` | Unknown |

Persisted queries: `voyagerPremiumDashPremiumPlanCheckout.ef669e9c0efcc9e95172941baeeec865`.
Response fields: `doRequestCheckoutPremiumDashPremiumPlanCheckout`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/checkout/PremiumCheckoutResult;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="c66dd8337a27141e"></a>

## fetchProducts

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRepository;->fetchProducts(Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumSurveyFeedbackForInput;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/chromium/net/impl/zzcv;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/TrackingContextForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/AppStoreAccountInformationForInput;ZLcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/ChooserFlowUIType;)Landroidx/lifecycle/LiveData;
```


<a id="95f327fd9e986c26"></a>

## submitFormResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/chooser/PremiumSurveyFeature;->submitFormResponse(Ljava/util/ArrayList;JI)V
```


<a id="a1828036f91773eb"></a>

## submitSurveyFeedback

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/chooser/PremiumSurveyFeature;->submitSurveyFeedback(JZLjava/util/List;I)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumSurveyFeedbackForInput$Builder;`. See the model inventory for field types.

<a id="39d572a06cab6d58"></a>

## fetchChatAvailability

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/chooser/vca/PremiumVCAChatAvailabilityFeature;->fetchChatAvailability()Landroidx/lifecycle/LiveData;
```

Path/URL literals (presence does not prove endpoint use): `/care/api/chatAvailability?workflow=`.

<a id="c703042233f82c95"></a>

## fixedParamsBuilder

DEX: `classes6.dex`. Return: `android.net.Uri$Builder`.

```text
Lcom/linkedin/android/premium/uam/chooser/vca/PremiumVCAUrlBuilder;->fixedParamsBuilder(Z)Landroid/net/Uri$Builder;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/care/embed/copilot/premiumChooserChatMobile`.

<a id="8b7cfd746256d3e4"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumCardPresenter$3;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideoPlayMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumButton;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumLearningVideoButton;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumCardPresenter;`. See the model inventory for field types.

<a id="f08a4bb3693c8cb8"></a>

## onRefresh

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumFeature$1;->onRefresh()Landroidx/lifecycle/LiveData;
```


<a id="ac10a23d1639c3e9"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumFragment$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumFlowViewData;`. See the model inventory for field types.

<a id="31592e7780cb1fc2"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumRepository$1;-><init>(Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="bd45a52cec6d22e2"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerPremiumDashMyPremiumFlow.7e69353ce5c5ee68484d2c7793a97de4`, `voyagerPremiumDashMyPremiumFlow.fa599ccfc8ac70d654716c8aaec90c24`.
Response fields: `doClaimRewardsPremiumDashMyPremiumFlow`, `premiumDashMyPremiumFlow`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumFlow;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="540e8fb9c505f2c3"></a>

## fetchMyPremiumFlow

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumRepository;->fetchMyPremiumFlow(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="ff16d32ac2c8408a"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/mypremium/GiftingFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="4de914d4783946f5"></a>

## createGiftingCoupon

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/mypremium/GiftingFeature;->createGiftingCoupon()V
```


<a id="459436220dc87087"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/mypremium/GiftingRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="6aa524292d20ee4e"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/uam/mypremium/GiftingRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PREMIUM_DASH_GIFTING_COUPON_DATA`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gifting/PremiumCoupon;`. See the model inventory for field types.

<a id="8633f50d869f843e"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/premium/uam/mypremium/MyPremiumFragment$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/bookingevents/ViewType;`, `Lcom/linkedin/android/premium/uam/mypremium/PremiumExploreBenefitsViewData;`. See the model inventory for field types.

<a id="dc6792d104cf43f5"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemFeature;`, `Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemRequest;`, `Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemRequestV2;`. See the model inventory for field types.

<a id="16ac40790fab3da5"></a>

## triggerRedeemCheckout

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemFeature;->triggerRedeemCheckout(Lcom/linkedin/android/premium/uam/redeem/RedeemCheckoutRequest;)V
```

Model declarations: `Lcom/linkedin/android/premium/uam/redeem/RedeemCheckoutRequest;`. See the model inventory for field types.

<a id="43ee1c25d51679c4"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/shared/PremiumFlowErrorViewUtils$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/ask/PR-CPAC`.

<a id="3cc65aa0e585476b"></a>

## launchShareIntent

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/shared/PremiumGiftingCardPresenter;->launchShareIntent(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gifting/PremiumCoupon;)V
```


<a id="dad1fbf26e00c1eb"></a>

## partialUpdateDashAllowOpenProfile

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/shared/PremiumTutorialCardsRepository;->partialUpdateDashAllowOpenProfile(Lcom/linkedin/android/tracking/v2/event/PageInstance;Z)Landroidx/lifecycle/LiveData;
```

Central routes: `PRIVACY_SETTINGS`.

<a id="6f3167f55c7fdc33"></a>

## partialUpdateDiscloseAsProfileViewrInfo

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/shared/PremiumTutorialCardsRepository;->partialUpdateDiscloseAsProfileViewrInfo(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/DiscloseAsProfileViewerInfo;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Central routes: `PRIVACY_SETTINGS`.

<a id="18815fccc6b4f802"></a>

## partialUpdatePagesAutoInvite

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/shared/PremiumTutorialCardsRepository;->partialUpdatePagesAutoInvite(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Z)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PremiumPageSettings$Builder;`. See the model inventory for field types.

<a id="4ded583885eae9d5"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/shared/PremiumViewDashUtils$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.

<a id="469da04d2efbae67"></a>

## findByCompany

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/webviewer/PremiumFeatureAccessRepository;->findByCompany(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="04672957182787ca"></a>

## findByType

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/uam/webviewer/PremiumFeatureAccessRepository;->findByType(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccessType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="e602b8777ab03662"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/premium/uam/webviewer/PremiumUpsellWebViewerFeature$$ExternalSyntheticLambda2;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccess;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="cda648af691560ae"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/webviewer/PremiumUpsellWebViewerFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/premium/uam/webviewer/PremiumFeatureAccessRepository;Lcom/linkedin/android/premium/uam/webviewer/PremiumUpsellWebViewerRepository;Lcom/linkedin/android/premium/uam/webviewer/PremiumUpsellWebViewerFooterTransformer;Landroid/os/Bundle;Lcom/linkedin/android/infra/shared/MemberUtil;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `toString(register:v1)` | Unknown |

Persisted queries: `voyagerIdentityDashProfileCustomAction.1fc106ee9ddcc7bb333fc415a3d6f360`.
Response fields: `identityDashProfileCustomActionByViewee`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/CustomAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccessType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3969902efd3a8b4b"></a>

## onReceivedHttpSSLError

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/uam/webviewer/PremiumUpsellWebViewerFragment;->onReceivedHttpSSLError(Landroid/webkit/SslErrorHandler;)V
```

Path/URL literals (presence does not prove endpoint use): `https://`.

<a id="19f8b893a20b60ba"></a>

## intercept

DEX: `classes6.dex`. Return: `com.linkedin.android.webrouter.core.Request`.

```text
Lcom/linkedin/android/premium/uam/webviewer/PremiumUpsellWebViewerUrlInterceptor;->intercept(Lcom/linkedin/android/webrouter/core/CurrentActivityGetter;Lcom/linkedin/android/webrouter/core/Request;)Lcom/linkedin/android/webrouter/core/Request;
```

Path/URL literals (presence does not prove endpoint use): `https://`, `https://www.linkedin-ei.com`, `https://www.linkedin.com`.

<a id="0fc84faff6b2a5b0"></a>

## fetchUpsellCardByPage

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/upsell/PremiumUpsellCardRepository;->fetchUpsellCardByPage(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="4943a1b7369fd819"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/premium/upsell/UpsellFeatureImpl$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/UrlViewingBehavior;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccess;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumButton;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumData;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/premium/uam/chooser/PremiumSurveyQuestionViewData;`, `Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumFlowViewData;`, `Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumViewData;`, `Lcom/linkedin/android/premium/uam/mypremium/PremiumExploreBenefitsViewData;`, `Lcom/linkedin/android/premium/uam/mypremium/PremiumSubscriptionDetailsModalViewData;`, `Lcom/linkedin/android/premium/upsell/PremiumDashUpsellByPageRequest;`, `Lcom/linkedin/android/premium/value/generativeAI/PremiumGenerativeIntentsViewData;`, `Lproto/sdui/actions/core/PresentationStyle;`. See the model inventory for field types.

<a id="fb598b77a43bcf1a"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/upsell/UpsellFeatureImpl$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/hiring/applicants/JobApplicantItemsFeature$JobApplicantsParam;`, `Lcom/linkedin/android/search/reusablesearch/SearchResultsArguments;`. See the model inventory for field types.

<a id="e437c872dfa7113e"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/upsell/UpsellFeatureImpl$2;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/premium/upsell/PremiumSalesNavigatorUpsellCardData;`, `Lcom/linkedin/android/premium/upsell/UpsellCardBySlotTypeArgument;`. See the model inventory for field types.

<a id="793caaa0257cf101"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/upsell/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="8b3d5994e7a758de"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/upsell/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="d86f5bf4637726a1"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/upsell/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="1b47f45614f6ac4e"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/upsell/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="d706da74d5ed3eae"></a>

## realtimeGraphQLHeaderProvider

DEX: `classes4.dex`. Return: `com.linkedin.android.messaging.realtime.RealtimeGraphQLHeaderProvider`.

```text
Lcom/linkedin/android/premium/util/PremiumApplicationModule;->realtimeGraphQLHeaderProvider()Lcom/linkedin/android/messaging/realtime/RealtimeGraphQLHeaderProvider;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/GraphQLQueryParams$Builder;`. See the model inventory for field types.

<a id="ad975bbfd3020370"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/NotificationSettingsRepository$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="174d65b854e2773d"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/NotificationSettingsRepository$1;-><init>(Lcom/linkedin/android/premium/value/NotificationSettingsRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/json/JSONObject;)V
```


<a id="17fbd7ffa5bd20d0"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/value/NotificationSettingsRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `NOTIFICATION_EDGE_SETTING`, `NOTIFICATION_SETTINGS_DASH`, `ORGANIZATION_DASH_ORGANIZATIONAL_PAGE_FOLLOW`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/premium/value/NotificationSettingsRepository$1;`. See the model inventory for field types.

<a id="19418e67fa75be8c"></a>

## partialUpdateSetting

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/value/NotificationSettingsRepository;->partialUpdateSetting(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Z)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationSetting$Builder;`. See the model inventory for field types.

<a id="8965727ce10485d3"></a>

## partialUpdateSettingGroup

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/value/NotificationSettingsRepository;->partialUpdateSettingGroup(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Z)Landroidx/lifecycle/LiveData;
```

Central routes: `PREMIUM_NOTIFICATION_SETTING_GROUPS`.

<a id="6f0a15c90e50c6f7"></a>

## submitForm

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/business/bookingEvent/BookingEventSetupActions;->submitForm(Lcom/linkedin/android/premium/value/business/bookingEvent/BookingEventSetupViewData;Lcom/linkedin/android/forms/FormsFeature;Lcom/linkedin/android/premium/value/business/bookingEvent/BookingEventSetupViewFeature;Lcom/linkedin/android/premium/view/databinding/BookingEventSetupFragmentBinding;Ljava/lang/String;)V
```


<a id="2e4a44cd68a56d81"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/business/bookingEvent/BookingEventSetupRepository$fetchBookingEventSetupViewsByEdit$1;-><init>(Lcom/linkedin/android/premium/value/business/bookingEvent/BookingEventSetupRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="da8d4dc7370216b4"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/value/business/bookingEvent/BookingEventSetupRepository$fetchBookingEventSetupViewsByEdit$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerPremiumDashBookingEventSetupViews.2f4637a710a43c460c91bdf385c00e4a`, `voyagerPremiumDashBookingEventSetupViews.b2a08b52c64b0f7b4dd2693ae01c4417`.
Response fields: `premiumDashBookingEventSetupViewsByEdit`, `premiumDashBookingEventSetupViewsByEntry`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/bookingevents/BookingEventSetupView;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="7bc590e9e08bebf4"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/premium/value/business/bookingEvent/BookingEventSetupViewFeature$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="7a2df613e4f5ea80"></a>

## access$handleErrorStatus

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormActions;->access$handleErrorStatus(Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormActions;Lcom/linkedin/android/architecture/data/Resource;)V
```


<a id="6d46a9ad0e7a01ea"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormFeature$premiumCustomButtonFormByGoalConfigLiveData$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormFeature$GoalConfigArguments;`. See the model inventory for field types.

<a id="ace5370d91ba893f"></a>

## postFormResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormFeature;->postFormResponse(Ljava/util/AbstractList;)V
```


<a id="29cb1e0fc6985430"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormRepository$deleteCustomButton$1;-><init>(Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="0db07635bf54b51a"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormRepository$deleteCustomButton$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerPremiumDashCustomButtonFormViews.1acc0071c0a795b301d08c24767c1a3e`, `voyagerPremiumDashCustomButtonFormViews.d495186c0a2b560911e80c835e193ef1`.
Response fields: `doDeleteCustomButtonPremiumDashCustomButtonFormViews`, `premiumDashCustomButtonFormViewsByViewer`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/custombutton/CustomButtonFormActionResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/custombutton/CustomButtonFormView;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="1ebc2e66466e6164"></a>

## submitFeaturedResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/business/generatedSuggestion/ProfileEnhancingClickListeners;->submitFeaturedResponse(Lcom/linkedin/android/premium/value/business/generatedSuggestion/ProfileGeneratedSuggestionFeature;Lcom/linkedin/android/infra/di/util/Reference;Landroidx/databinding/ObservableField;Lcom/linkedin/android/premium/view/databinding/ProfileGeneratedSuggestionProfileEnhancingStepBindingImpl;Landroidx/databinding/ObservableField;Lcom/linkedin/android/premium/value/business/generatedSuggestion/view/ProfileEnhancingStepViewData;)V
```

Model declarations: `Lcom/linkedin/android/premium/value/business/generatedSuggestion/ProfileGeneratedSuggestionButtonData;`. See the model inventory for field types.

<a id="1d41d23f6fa33812"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/value/business/generatedSuggestion/ProfileGeneratedSuggestionFeature$createFeedbackLiveData$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGenerativeAiFeedbackType;`. See the model inventory for field types.

<a id="9af0a5f7484f2145"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/generativeAI/InlineGenerativeIntentsBottomSheetPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1487434`.

<a id="5d27346f4e9d3146"></a>

## fetchPremiumGAIQueryContextBasedMessage

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/value/generativeAI/PremiumGAIComposeRepository;->fetchPremiumGAIQueryContextBasedMessage(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/premium/PremiumGAIMessageQueryContextForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;Z)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `queryContext` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerPremiumDashGAIMessages.7f9efe139e651f25dab465c37bd8cd71`.
Response fields: `doGenerateMessagePremiumDashGAIMessages`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/PremiumGAIMessage;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="d7d54d11c10eac83"></a>

## fetchGenerativeAISurvey

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/premium/value/generativeAI/PremiumGenerativeAIFeedbackFeatureImpl;->fetchGenerativeAISurvey(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGenerativeAiFeedbackType;Lcom/linkedin/gen/avro2pegasus/events/common/messaging/partner/PremiumGeneratedContentType;Ljava/lang/String;Lcom/linkedin/android/premium/value/generativeAI/PremiumGenerativeAIProductType;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `feedbackType` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMessagingDashPremiumGenerativeAiFeedbackForms.5f77034a88b5050504ed0ac2be1478ef`.
Response fields: `messagingDashPremiumGenerativeAiFeedbackFormsByFeedbackType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGenerativeAiFeedbackForm;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="9c8ba33b21082943"></a>

## collect

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/premium/value/generativeAI/PremiumGenerativeAIFeedbackFormsRepository$fetchFeedbackFormsResponse$$inlined$map$1;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="d83a4f831306cbb2"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/generativeAI/PremiumGenerativeAIFeedbackFragmentV2;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `feedbackType` | `register:v11` | Unknown |

Persisted queries: `voyagerPremiumDashPremiumGAIFeedbackForms.82def31381c796b9518b70990f9ef0b1`.
Response fields: `premiumDashPremiumGAIFeedbackFormsByFeedbackType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/premium/PremiumGAIFeedbackForm;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="ca3955574ca4cd6d"></a>

## apply

DEX: `classes6.dex`. Return: `com.linkedin.android.premium.value.insights.organization.InsightsViewData`.

```text
Lcom/linkedin/android/premium/value/insights/organization/InsightsTabErrorTransformerImpl;->apply(Lcom/linkedin/android/datamanager/DataManagerException;)Lcom/linkedin/android/premium/value/insights/organization/InsightsViewData;
```


<a id="ab763d188458d61c"></a>

## apply

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/premium/value/insights/organization/InsightsTabErrorTransformerImpl;->apply(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="c1996ea5fb5989e9"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository$2;-><init>(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/landingpages/LandingPagesRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="39848994bb27a633"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository$2;-><init>(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="bf4f88ce661b7b5c"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository$2;-><init>(Lcom/linkedin/android/pages/admin/shareActor/OrganizationActorRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPermissionsForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPagePermissionsForInput;Ljava/util/Map;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="cd46734f56da3833"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository$2;-><init>(Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="c4f603d068ae6111"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository$2;-><init>(Lcom/linkedin/android/publishing/reader/ArticleReaderRepository$FirstPartyArticleCarouselArgs;Lcom/linkedin/android/publishing/reader/ArticleReaderRepositoryImpl;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/ArticlesRelatedBy;`. See the model inventory for field types.

<a id="1991751c51aa0de0"></a>

## getAggregateRequestBuilder

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository$2;->getAggregateRequestBuilder()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```

Central routes: `MUX`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/MemberHandle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/PageContent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="20cdcf7dd9370967"></a>

## parseAggregateResponse

DEX: `classes6.dex`. Return: `com.linkedin.android.infra.AggregateResponse`.

```text
Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository$2;->parseAggregateResponse(Ljava/util/Map;)Lcom/linkedin/android/infra/AggregateResponse;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="6977ad2d8db06321"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository$1;-><init>(Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="a9b9b95796f54d61"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository$1;-><init>(Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="33ad4af1434ebcee"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository$1;-><init>(Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="09cceaca300ccecc"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `shareableLinkKey` | `singleton(field:Lcom/linkedin/android/premium/value/interviewhub/InterviewHubPemMetadata;->deleteAnswerMetadata Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)` | Unknown |
| `questionUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;->premiumGraphQLClient Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;,m(field:Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;->premiumGraphQLClient Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;,voyagerPremiumDashQuestionResponses.6c159e3` | Unknown |
| `assessmentQuestionResponseUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;->premiumGraphQLClient Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;,m(field:Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;->premiumGraphQLClient Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;,voyagerPremiumDashQuestionResponses.5a45c0b` | Unknown |

Persisted queries: `voyagerPremiumDashQuestionResponses.5a45c0ba14b1815e23d4bca485bb4b75`, `voyagerPremiumDashQuestionResponses.6c159e37ea1c9f34e93e1e915ba083d2`, `voyagerPremiumDashQuestionResponses.73505588eb8ff842e4c3361d052f4342`.
Response fields: `premiumDashQuestionResponsesById`, `premiumDashQuestionResponsesByQuestion`, `premiumDashQuestionResponsesByShareableLinkKey`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="b4c475503bdbe253"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository$6;-><init>(Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="486b586fa4278bf7"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository$6;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="0a8b05b51b136ad2"></a>

## buildQuestionResponseUrl

DEX: `classes6.dex`. Return: `android.net.Uri$Builder`.

```text
Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;->buildQuestionResponseUrl(Ljava/lang/String;)Landroid/net/Uri$Builder;
```

Central routes: `PREMIUM_DASH_QUESTION_RESPONSES`.

<a id="b157d46c2e0b0ae9"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/learning/InterviewPrepLearningContentFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="3b56f02942451eeb"></a>

## createNewQuestionResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/questionresponse/QuestionResponseFeature;->createNewQuestionResponse(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponse;)V
```


<a id="f8289599f4ffab37"></a>

## partialUpdateQuestionResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/questionresponse/QuestionResponseFeature;->partialUpdateQuestionResponse(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponse;Ljava/lang/String;Lorg/json/JSONObject;Z)V
```


<a id="9b711f6117112e13"></a>

## processSuccessResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/questionresponse/ReportQuestionResponseListener;->processSuccessResponse(Lcom/linkedin/semaphore/client/android/ReportEntityResponse;Lcom/linkedin/semaphore/client/android/ReportEntityRequest;)V
```


<a id="09d1541a5e54ec26"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/questionresponse/RequestFeedbackOnClickListener$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponse$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponseContentUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponseContentUnionForWrite$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponseVideoContent$Builder;`, `Lcom/linkedin/android/premium/value/interviewhub/questionresponse/RequestFeedbackOnClickListener;`, `Lcom/linkedin/android/premium/value/interviewhub/questionresponse/VideoQuestionResponseEditableViewModel;`. See the model inventory for field types.

<a id="29502b858c4e2a2e"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/interviewhub/questionresponse/RequestFeedbackOnClickListener$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/premium/value/interviewhub/questionresponse/QuestionResponseFeature;`. See the model inventory for field types.

<a id="ae2b83eb0dddd41a"></a>

## fetchFilters

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/value/invitations/InviteFollowersOfSimilarPagesFeatureImpl;->fetchFilters(Lcom/linkedin/android/search/filters/SearchFiltersMap;)V
```

Model declarations: `Lcom/linkedin/android/premium/value/invitations/InviteFollowersOfSimilarPagesFeatureImpl;`, `Lcom/linkedin/android/premium/value/invitations/InviteFollowersOfSimilarPagesFeatureImplKt;`. See the model inventory for field types.

<a id="b2d7416e9a4d0dff"></a>

## getGraphQLRequestBuilder$1

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/premium/value/smallbusiness/trendingcontent/TrendingContentUpdatesFeature;->getGraphQLRequestBuilder$1(IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `count` | `valueOf(parameter:arg1)` | Unknown |
| `paginationToken` | `register:v5` | Unknown |
| `start` | `register:v3` | Unknown |

Persisted queries: `voyagerFeedDashPremiumTrendingUpdates.45b599c01fd6fea358a205f9261bfbc2`.
Response fields: `feedDashPremiumTrendingUpdatesBySmallBusinessAudience`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="71a883de0628822d"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="fc0b5140dd0ef691"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="9909b90e128ee4e6"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="bd8be6483d63be63"></a>

## internalGetViewDataBinding0$14

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/view/DataBinderMapperImpl;->internalGetViewDataBinding0$14(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="b513926730e43f14"></a>

## internalGetViewDataBinding1$14

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/view/DataBinderMapperImpl;->internalGetViewDataBinding1$14(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="7050152b64615212"></a>

## internalGetViewDataBinding2$7

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/view/DataBinderMapperImpl;->internalGetViewDataBinding2$7(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="5be01f966e0c23ef"></a>

## internalGetViewDataBinding3$5

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/view/DataBinderMapperImpl;->internalGetViewDataBinding3$5(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="0ca33026997c6d83"></a>

## internalGetViewDataBinding4$4

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/view/DataBinderMapperImpl;->internalGetViewDataBinding4$4(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="9d7f29c865a67a07"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/premium/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="7e1e95f5e5b941ef"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/premium/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
