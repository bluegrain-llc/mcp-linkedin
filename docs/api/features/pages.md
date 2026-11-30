# pages: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invoke](#f13cd1137cc04b90) | arg0: java.lang.Object |  |
| [<init>](#3f7c47dac34f6d25) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: com.linkedin.android.careers.shared.DataManagerAggregateRequestProvider, arg4: com.linkedin.android.careers.shared.requestconfig.RequestConfig |  |
| [<init>](#c1606294231c6d5d) | arg0: com.linkedin.android.pages.OrganizationActorDataManager, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationPermissionsForInput, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationalPagePermissionsForInput |  |
| [<init>](#522257c3af2ff1a6) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.util.LinkedHashMap, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [getAggregateRequestBuilder](#658186b1ed5f64ad) |  |  |
| [parseAggregateResponse](#d18995511b006f5d) | arg0: java.util.Map |  |
| [<init>](#79bfec4ffac5e72c) | arg0: int, arg1: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg2: com.linkedin.android.datamanager.DataManager, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.Object, arg5: java.lang.Object |  |
| [<init>](#7d4b864b341f6f5f) | arg0: com.linkedin.android.mynetwork.invitations.InviteePickerSearchRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadQueryForInput, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d9bab8ea8b49e90b) | arg0: com.linkedin.android.notifications.NotificationSettingsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#4574a6292200e468) | arg0: com.linkedin.android.notifications.NotificationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: android.net.Uri, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#34255120fe816f26) | arg0: com.linkedin.android.notifications.optin.EdgeSettingsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#c75723e77ee86fce) | arg0: com.linkedin.android.notifications.ratetheapp.RateTheAppRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.voyager.common.RTAFeedback, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#89febc195273628b) | arg0: com.linkedin.android.pages.PagesAnalyticsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.merged.gen.common.TimeRangeForInput, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#ba65a1a322693611) | arg0: com.linkedin.android.pages.PagesAnalyticsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.merged.gen.common.ClosedTimeRangeForInput, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d3f4851e6ccde5dc) | arg0: com.linkedin.android.pages.PeopleExplorerRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.List, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#878616c55e0ec9f1) | arg0: com.linkedin.android.pages.admin.OrganizationLeadAnalyticsRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#b2c9b0913af70af6) | arg0: com.linkedin.android.pages.admin.PagesAdminNotificationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: android.net.Uri, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#2b101264188b9072) | arg0: com.linkedin.android.pages.admin.PagesDashAdminRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.util.List, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#3761fbb8da9cd156) | arg0: com.linkedin.android.pages.admin.shareActor.OrganizationActorRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationPermissionsForInput, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#1bb4c886fbaf04b9) | arg0: com.linkedin.android.pages.organization.OrganizationEventRepo, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.events.ProfessionalEventTimeBasedFilter, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#b5c3be3c04e6bdd4) | arg0: com.linkedin.android.pages.organization.OrganizationReusableCardRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#a4a8f77a5aa42b8d) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.pages.inbox.PagesInboxSettingsRepository, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#44e7c74efa6e6a83) | arg0: com.linkedin.android.premium.uam.cancellation.PremiumCancellationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.cancellation.PremiumCancelFlowContextForInput, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#c0f614a3ac88cd65) | arg0: com.linkedin.android.premium.uam.cancellation.PremiumCancellationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: org.json.JSONObject |  |
| [<init>](#8fca63641318d197) | arg0: com.linkedin.android.premium.uam.chooser.PremiumSurveyRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.PremiumSurveyFeedbackForInput, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: org.chromium.net.impl.zzcv |  |
| [<init>](#d72b994cbe7dabf4) | arg0: com.linkedin.android.premium.uam.chooser.PremiumSurveyRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: org.chromium.net.impl.zzcv |  |
| [<init>](#66ce81b2a9e06c45) | arg0: com.linkedin.android.premium.uam.webviewer.PremiumFeatureAccessRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#f6dcc0253e7dd38d) | arg0: com.linkedin.android.premium.uam.welcomeflow.DashWelcomeFlowCardsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d192b463b8116a4e) | arg0: com.linkedin.android.premium.value.business.bookingEvent.BookingEventSetupRepository, arg1: java.util.ArrayList, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.lang.String, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#b829b7a476e8ce9a) | arg0: com.linkedin.android.premium.value.business.customButton.PremiumCustomButtonFormRepository, arg1: java.util.List, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.custombutton.ViewType, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#12da5655edd0ff8a) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.premium.value.business.generatedSuggestion.ProfileGeneratedSuggestionRepositoryImpl, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.ProfileField, arg3: java.util.List, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#a4e7dfa137fe0e0f) | arg0: java.lang.String, arg1: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#ca9f1655f9f05ac2) | arg0: java.lang.String, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.pages.admin.PagesDashAdminRepository, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#515753cbe36dc946) | arg0: org.json.JSONObject, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg3: com.linkedin.android.pages.PagesDashRequestAdminAccessRepository, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [getDataManagerRequest](#241f2e2052df3bba) |  | ORGANIZATION_ADMINISTRATORS_DASH, PAGES_MESSAGING_INBOX_UPDATE, PREMIUM_SURVEY, voyagerIdentityDashProfileGeneratedSuggestions.81d856dda64e95d01874041c307b6538, voyagerOrganizationDashDiscoverCardGroups.40da48a9854741e30153bfeccbf5460f, voyagerOrganizationDashLeadAnalytics.eab468b5fdeee65d884697c4d00f4d1c, voyagerOrganizationDashOrganizationMetrics.3348dec0c1820c25789725ed6d00ed9a, voyagerOrganizationDashOrganizationPeopleGroupings.ecfa0f7788cd7c9e5ec96d991013827c, voyagerOrganizationDashPageBadge.f98876f0daf131588c8d657be685d885, voyagerOrganizationDashProducts.84e433426a1b8da2e794077070ea47db, voyagerPremiumDashBookingEventSetupViews.3f31883d7a691fbd75f600af5dccce0c, voyagerPremiumDashCustomButtonFormViews.81b0571e5c2f8ff1a56aa6c2313bfeba, voyagerPremiumDashFeatureAccess.f265e983295f783985c11ac56cee4671, voyagerPremiumDashInterviewPrepLearningContent.b26e479924f7bc94671be26a73e27ff6, voyagerPremiumDashPremiumCancelFlow.4c04887f53f1bca3360e87ffb1efccf3, voyagerPremiumDashPremiumSurveyFeedback.6cbf1c64854a9189d04924f3c8103d83, voyagerPremiumDashPremiumWelcomeFlow.e3c3ad96c5acb33403166f916270998c, voyagerPremiumDashUpsellSlotContent.97f8b341a6da9bb7e69f66138c58a696, voyagerPremiumDashUpsellSlotContent.ea342117ee70d57b502758be055265dd |
| [<init>](#7a8f43ceb3ab2839) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String, arg5: int |  |
| [<init>](#8421923adbe008f5) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#ab07aa14ce8ad035) | arg0: com.linkedin.android.mynetwork.cohorts.CohortsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#3735f7a62c02986b) | arg0: com.linkedin.android.mynetwork.heathrow.HeathrowOrganizationProfileRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#55f8e6f88d54e0f9) | arg0: com.linkedin.android.news.rundown.RundownRepository, arg1: int, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.lang.String, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#95196858c9c8470f) | arg0: com.linkedin.android.news.storyline.StorylineRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.lang.String, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#69b757c1863fc3ba) | arg0: com.linkedin.android.pages.PagesAnalyticsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#ec254fad17397a58) | arg0: com.linkedin.android.pages.admin.PagesAdminNotificationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#f77b6e732a3edc6f) | arg0: com.linkedin.android.pages.admin.PagesNewsletterRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#22013a8f4def8ecd) | arg0: com.linkedin.android.pages.admin.competitor.PagesCompetitorAnalyticsEditRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#ce90e250c25fd873) | arg0: com.linkedin.android.pages.admin.manageadmin.PagesManageIntegrationsRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#c6469542cb7fb77e) | arg0: com.linkedin.android.pages.member.PagesViewerOptRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#e2414987b16c4f08) | arg0: com.linkedin.android.pages.organization.OrganizationLeadGenFormRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#1125b59bb796b6d9) | arg0: com.linkedin.android.pages.organization.OrganizationLeadGenFormRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#2e80e0bbdd36834d) | arg0: com.linkedin.android.pages.organization.OrganizationPageOnboardingPromosRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#92c3033ab63fd648) | arg0: com.linkedin.android.pages.organization.PagesDashSimilarCompaniesRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#e8e9aaf65ac66b00) | arg0: com.linkedin.android.pages.organization.WorkplacePolicyRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#8a9a81b3d50dbd31) | arg0: com.linkedin.android.pages.orgpage.navigation.PagesMenusRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#bf6922b3cab2ba92) | arg0: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg1: java.util.ArrayList, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#9dfaf264e86cbd46) | arg0: com.linkedin.android.pages.productmarketplace.ProductRecommendationRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#3c351e3623643672) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Skill, arg1: com.linkedin.android.pages.organization.ProductSkillsRepository, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#6dd067ae01301511) | arg0: com.linkedin.android.pegasus.gen.common.JsonModel, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#58f932267895b5b5) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pages.member.PagesEdgeSettingRepository, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#3433a1c7640c2654) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: int |  |
| [<init>](#6bef1e5b82b35c39) | arg0: java.lang.String, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.pages.organization.PagesDashSimilarCompaniesRepository, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#ab6a9956294abd8f) | arg0: java.lang.String, arg1: com.linkedin.android.pages.orgpage.navigation.PagesAdminNavRepository, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#55414716eda657ff) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pages.PagesContentSeriesRepository, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#4630c1c310ffdecc) | arg0: org.json.JSONObject, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pages.productmarketplace.ProductRecommendationRepository, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [getDataManagerRequest](#25d0db92688c734b) |  | IDENTITY_NORMALIZED_PROFILES, ME_FEED_CARDS, NOTIFICATION_EDGE_SETTING, ORGANIZATION_DASH_SUGGESTIONS, ORGANIZATION_PRODUCT_MARKETPLACE_REVIEW_FORM, ORGANIZATION_PRODUCT_MICRO_SURVEY, PAGES_RESTRICTION_DELETE, PROFILE_DASH_SKILLS, PUBLISHING_DASH_CONTENT_SERIES, RELATIONSHIPS_COHORTS, voyagerIdentityDashProfilePositions.e5cd3c0450224c5019714863c07fb27d, voyagerIdentityDashProfiles.b72accdd6f31f264aff5dcf90de2535d, voyagerJobsDashOrganizationWorkplacePolicies.a7381a48e819ba680e34542d2bd9b8aa, voyagerJobsTalentBrandDashOrganizationCommitments.e465857a3199c26bde4c920594390a08, voyagerOrganizationDashCompanies.2795b8923f52a9534d1d6d6b8454e1c6, voyagerOrganizationDashCompanies.6fa20f2948712b1465b23e23de3eab7c, voyagerOrganizationDashCompanies.7b4a3a9e37023106cf3e3e4a9beb3664, voyagerOrganizationDashCompanies.98f469f74fbe9c60c2a041228151c4fd, voyagerOrganizationDashCompanies.b2c9b85d2a6ac190afc97bd6474a0491, voyagerOrganizationDashOnboardingItems.02acde300bae0195a1878de0853167b6, voyagerOrganizationDashOrganizationAdministrators.743ac44d73fd630267bef25270d61b93, voyagerOrganizationDashOrganizationPostHighlightCards.2a4505daf395b86a1f10b0544022d1f9, voyagerOrganizationDashOrganizationalPageAdminNavigation.1f999628c8decc62bd1ef78692bd37ee, voyagerOrganizationDashOrganizationalPageMenus.31567770777963b44473218857261c19, voyagerOrganizationDashProductUsageSurveys.c84045b672203c9f07ed926150cb4827 |
| [onNetworkResult](#5618ea491130c9fd) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [<init>](#51e8ac0aa7fe02a5) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: com.linkedin.android.mynetwork.invitations.InvitationsDashRepositoryImpl, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#657eb14065de31a3) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: com.linkedin.android.pem.PemTracker, arg4: com.linkedin.android.infra.lix.LixHelper, arg5: org.chromium.net.impl.zzdw, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg8: com.linkedin.android.premium.analytics.SurfaceType |  |
| [<init>](#33d5e981f3532870) | arg0: com.linkedin.android.notifications.multisetting.NotificationsMultiSettingRepository, arg1: java.util.ArrayList, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.notifications.MultiSettingUseCase, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#a6cd44e293875bc6) | arg0: com.linkedin.android.notifications.push.NotificationsPushRegistrationRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#10a5c65a0f40f7b5) | arg0: com.linkedin.android.pages.PagesAnalyticsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.merged.gen.common.ClosedTimeRangeForInput, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#07573bbcacc8bf38) | arg0: com.linkedin.android.pages.admin.manageadmin.PagesManageIntegrationsRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.RoleState, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#3ec1fa003f3bb1bc) | arg0: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#ea692fec086a33b7) | arg0: com.linkedin.android.premium.analytics.card.AnalyticsCardRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.util.ArrayList, arg3: com.linkedin.android.search.filters.SearchFiltersMap, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.premium.analytics.SurfaceType |  |
| [<init>](#88b1bdad2bcf38a7) | arg0: com.linkedin.android.premium.analytics.export.AnalyticsExportRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.chromium.net.impl.zzdw, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg6: com.linkedin.android.premium.analytics.SurfaceType |  |
| [<init>](#efa48a36e081dae8) | arg0: com.linkedin.android.profile.completionhub.PCHubRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#e8bab9e5736eb361) | arg0: com.linkedin.android.profile.components.VerificationsComponentRepositoryImpl, arg1: java.lang.String, arg2: java.util.List, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.InlineVerificationUseCase, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#ed32810d2c3df698) | arg0: com.linkedin.android.profile.components.topvoice.ProfileTopVoiceRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#673040db3fc7ca97) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.util.List, arg3: com.linkedin.gen.avro2pegasus.events.common.identity.ProfileFormEntryPoint, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.lang.String |  |
| [<init>](#8d5cf25d917f2867) | arg0: com.linkedin.android.profile.edit.builder.ProfileBuilderRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.profilebuilder.ProfileBuilderExperienceStatusOption, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#7dff8e5a5dbeab6a) | arg0: com.linkedin.android.profile.toplevel.ProfileSubscriptionRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.edgesetting.EdgeSetting |  |
| [<init>](#cd79d167050487a5) | arg0: com.linkedin.android.search.coach.SearchMentionsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9e1e2ed8621d44cf) | arg0: com.linkedin.android.search.serp.SearchResultsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.edgesetting.EdgeSetting |  |
| [<init>](#9a3528d076f0ef81) | arg0: com.linkedin.android.sharing.framework.UGCPostRepositoryImpl, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.ShareLifeCycleState, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.util.Set, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#e7255818da6c5b37) | arg0: com.linkedin.android.sharing.framework.repost.RepostRepositoryImpl, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.repost.Repost, arg3: androidx.collection.ArrayMap, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#142e373bd44ae5e1) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.sharing.framework.WritingAssistantRepositoryImpl, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.text.TextViewModel, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#f05fd8360639e8cc) | arg0: com.linkedin.android.trust.reporting.ReportingFormPageRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.semaphore.ContentSource |  |
| [<init>](#f1c55c84e384e610) | arg0: com.linkedin.android.typeahead.cluster.TypeaheadClusterRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.ArrayList, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.typeahead.TypeaheadRouteParams |  |
| [<init>](#526413fc19fe3aa4) | arg0: com.linkedin.android.typeahead.messaging.MessagingDashTypeaheadRepository, arg1: java.util.ArrayList, arg2: java.lang.String, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#18d25d72f8fcb370) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.JsonModel, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.notifications.badger.BadgerRepository, arg4: com.linkedin.android.l2m.badge.BadgeType, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#69051c3f32b9ce69) | arg0: java.lang.String, arg1: com.linkedin.android.publishing.reader.aiarticle.AiArticleUpdateRepositoryImpl, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#38e714c58e57feb5) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.notifications.push.NotificationsPushRegistrationRepository, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#2d8027b0eab7598b) | arg0: java.lang.String, arg1: com.linkedin.android.typeahead.sharing.TypeaheadSharingMentionsRepository, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.typeahead.TypeaheadRouteParams, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#c7bb98c6b4524e60) |  | COMPANY_DASH, FEED_REPOSTS, TRUST_DASH_CONTENT_REPORTING_FORM, WRITING_ASSISTANT_GENERATE_TEXT, voyagerContentcreationDashShares.3f82a2271a8c6a93dae7661d0e57ed26, voyagerIdentityDashInlineVerification.457eab64fc49e140e3f08096002af503, voyagerIdentityDashProfileBuilderSections.42ebe08c712be9c65be633393add7ac2, voyagerIdentityDashProfileEditFormPages.fb01e592800953eaa728cb21241a8323, voyagerIdentityDashProfileGoals.1c62ac608c59fecc62def9b204cfcb2b, voyagerIdentityDashProfileTopVoiceBadgeDetails.aafcc61c17c4dcf3efbb903ea000a426, voyagerNotificationsDashMultiSettingPrompt.37d8e9ad1af59746dc162d98d5530edb, voyagerOrganizationDashOrganizationAdministrators.387f55346526e4646d34f40be9ba67a9, voyagerOrganizationDashOrganizationMetrics.53ba7ef7b4d87f2499da681fd5078763, voyagerPremiumDashAnalyticsCard.55aaebed94218775b9b8c6b361d8932a, voyagerRelationshipsDashCustomInviteComposeView.f24aabf015c1d32204ca25f61b355877, voyagerSearchDashCoachMentionsCluster.641ea69b9d2663803d69d1d43d655c75, voyagerSearchDashReusableClusteredTypeahead.6e7335760075be6a9bdeaf5959967b37, voyagerSearchDashSharing.021133d38b88a4f99207a95d715275cb |
| [onNetworkResult](#01d5f8e55ed7b7a8) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [requestOrganizationAdminAccess](#be1db0159d9520d3) | arg0: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String, arg3: boolean |  |
| [safeAddActorHeader](#05f822ce100913de) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.pegasus.gen.common.Urn |  |
| [getRequestForPage](#111ad73404a4ea67) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerFeedDashOrganizationalPageUpdates.e49a3ff9a21225486098b37f75e62ab5, voyagerGroupsDashGroupInsights.df0c5704a18baa6ff19ffdf353ee2ace, voyagerGroupsDashGroups.d8bb3b13d0fbf6ba4a663c29da58a3a9, voyagerGroupsDashGroups.f9947d514a15d572e8f9140575b1dc4c, voyagerIdentityDashProfileComponents.9463e430f904dd114fe856c8f23008ff, voyagerJobsDashJobsFeed.7feda7f00a84cd8427d4472e31723281, voyagerJobsDashSearchFilterClustersResource.4a3b04e4d980bf06ab986f66ef129f4e, voyagerJobsDashSearchFilterClustersResource.7460673af11d29572aab0b4d5fccf75e, voyagerJobsDashSkillAssessmentCards.11bc940098b8fc367955a188265ba07d, voyagerOrganizationDashOrgPageToEntityBlocks.12868ae36025a9d287bb0cc85c952029, voyagerOrganizationDashOrganizationalPageFollow.22b9e726f9c555b75a2c28a24f531c3b, voyagerRelationshipsDashSentInvitationViews.6f571b3dcee46f55815d0f993e0382d8 |
| [updatePageFollow](#880729e5500417b3) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationalPageFollow, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.FollowState, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [onClick](#a7508c035d25cf05) | arg0: android.view.View |  |
| [onClick](#17485b8be2e1e09c) | arg0: android.view.View |  |
| [showErrorView$3](#a0cd153c04571f13) | arg0: java.lang.Throwable |  |
| [attachGraphQLPemTracking](#5d855fd31862be17) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [attachPemTracking](#f5244d7b777d56a9) | arg0: com.linkedin.android.datamanager.DataRequest$Builder, arg1: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [trackErrorPage](#9b173057dc2b17d0) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: java.lang.Throwable |  |
| [invoke](#8be1454233a74a4e) | arg0: java.lang.Object |  |
| [<init>](#efacc0ec29865604) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.pages.PagesStaticUrlRepository |  |
| [openInWebViewer](#1e7e17ab50a34385) | arg0: java.lang.String |  |
| [fetchOrganizationPeopleProfile](#fae630e387238df5) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationPeopleGroupingType, arg2: com.linkedin.android.infra.paging.PagedConfig, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String, arg5: com.linkedin.android.architecture.clearable.ClearableRegistry |  |
| [isDataManagerExceptionWithSuccessStatusCode](#6fe61c97ba1f44f7) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [<init>](#ffbd25b3bba332a1) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg4: com.linkedin.android.pages.admin.PagesAdminOrganizationRoleRepository, arg5: com.linkedin.android.pages.admin.PagesAdminAssignRoleTransformer | voyagerOrganizationDashOrganizationRoleTypes.e7572f547c3b689a07ea989e802188e2 |
| [attachViewData](#8d5eb04d3b41d5fa) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [onLoadWithArgument](#f0523c0287252aa2) | arg0: java.lang.Object |  |
| [dashBatchUpdateOrganizationRoles](#800811f2e06de9cb) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationRole, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationRole |  |
| [getDataManagerRequest](#965ee078907b8dd4) |  | SCREENING_QUESTION_TALENT_QUESTION |
| [onRefresh](#8b124d6b3e279d26) |  | voyagerRelationshipsDashCommunityInviteeSuggestions.f51c8a3ea83d33c18e369f03637ce436 |
| [onChanged](#3af4ef640249d9f3) | arg0: java.lang.Object |  |
| [updateDashCardInCache](#daf859fa6a762227) | arg0: java.lang.String, arg1: boolean |  |
| [onLoadWithArgument](#b69b1b417a8d95c9) | arg0: java.lang.Object |  |
| [<init>](#b45f37cb58992cd8) | arg0: com.linkedin.android.pages.PagesAnalyticsRepository, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: android.os.Bundle, arg4: com.linkedin.android.rumclient.RUMClient, arg5: com.linkedin.android.rumclient.RumSessionProvider, arg6: com.linkedin.android.pages.admin.PagesAnalyticsHighlightsDashTransformer, arg7: com.linkedin.android.pages.admin.PagesAnalyticsPostCardTransformer, arg8: com.linkedin.android.pages.admin.PagesAnalyticsCompetitorPostCardTransformer, arg9: com.linkedin.android.pages.admin.PagesLeadAnalyticsHighlightsCardTransformer, arg10: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg11: com.linkedin.android.pages.admin.PagesPermissionUtils |  |
| [onViewCreated](#a88f8b3f1bdd5221) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#bbd55304bef7d9f5) | arg0: com.linkedin.android.pages.admin.PagesDashAdminRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#38e73c567e11a127) | arg0: java.lang.String, arg1: com.linkedin.android.pages.admin.PagesDashAdminRepository, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: int |  |
| [getDataManagerRequest](#32ad6b7614a55a80) |  | voyagerIdentityDashProfiles.b5f862ee6918ac8f993c02d1c125def5 |
| [fetchGraphQLNotificationCardsByOrganization](#ddbaf303f9ef191c) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String[], arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.paging.PagedConfig |  |
| [markDashAdminNotificationCardsCountAsRead](#01af32b254abac01) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [onViewCreated](#b6b458dde77a8840) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onClick](#af5a18adbe6caf7d) | arg0: android.view.View |  |
| [onLoadWithArgument](#0d6648792c908139) | arg0: java.lang.Object |  |
| [invoke](#54644178e0882127) | arg0: java.lang.Object |  |
| [onViewCreated](#07a5628dafb983d3) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#4d1dc7659000769d) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: com.linkedin.android.rumclient.RumSessionProvider, arg2: com.linkedin.android.pages.organization.CompanyRepository, arg3: java.lang.String, arg4: android.os.Bundle |  |
| [onViewCreated](#5540e4997f8abc20) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#ddfab7b13dc7f881) | arg0: com.linkedin.android.pages.admin.PagesNewsletterRepository, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: android.os.Bundle |  |
| [invoke](#cd32cfa0d062bd4f) | arg0: java.lang.Object |  |
| [onViewCreated](#3ffdc40b8e6025d0) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onViewCreated](#0c39699fe90fdeb6) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [advertisingGuidelines](#3a7eaa69a3e47311) |  |  |
| [linkedInAdsAgreement](#8b6104364a8c2481) |  |  |
| [<init>](#00073e8235b0226c) | arg0: com.linkedin.android.pages.admin.companytab.PagesAdminDashboardRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String, arg5: int |  |
| [getDataManagerRequest](#31ed5268426b4dda) |  | voyagerOrganizationDashSuggestedPageActionCards.8a1a04397c6209712c125589db3107c1, voyagerOrganizationDashSuggestedPageActionCards.e633c934968df799fa4b99b03b124917 |
| [invoke](#664f0c0ae8a5b95e) | arg0: java.lang.Object |  |
| [onBind](#68462cb1bed1010c) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onLoadWithArgument](#766ad027deed47f6) | arg0: java.lang.Object |  |
| [onChanged](#b33b2e2d96ee4994) | arg0: java.lang.Object |  |
| [onBind](#c39dd1f34bab66ab) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onClick](#bd6286bd4ac9453b) | arg0: android.view.View |  |
| [createGraphQLRequest$1](#a399243209d5de3c) | arg0: int, arg1: int, arg2: java.lang.String |  |
| [createGraphQLRequest$2](#046d385e77aee3f5) | arg0: int, arg1: int, arg2: java.lang.String |  |
| [<init>](#76e53bc78368e521) | arg0: com.linkedin.android.pages.admin.leadanalytics.PagesLeadAnalyticsCardTransformer, arg1: com.linkedin.android.pages.admin.OrganizationLeadAnalyticsRepository, arg2: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg3: java.lang.String, arg4: android.os.Bundle |  |
| [invoke](#1645063750ed0da3) | arg0: java.lang.Object |  |
| [<init>](#de0abb475bd6f520) | arg0: android.os.Bundle, arg1: com.linkedin.android.pages.admin.manageadmin.PagesUpdateIntegrationTransformer, arg2: com.linkedin.android.pages.admin.manageadmin.PagesOrganizationAdministratorsTransformer, arg3: com.linkedin.android.pages.admin.manageadmin.PagesManageIntegrationsRepository, arg4: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg5: java.lang.String |  |
| [onClick](#1fb5bbd04f484003) | arg0: android.view.View |  |
| [onRefresh](#beebec040371d812) |  |  |
| [<init>](#272ce225e873da61) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.rumclient.RumSessionProvider, arg4: com.linkedin.android.pages.member.render.PagesReusableCardGroupTransformer, arg5: com.linkedin.android.pages.organization.OrganizationReusableCardFlowRepository, arg6: kotlin.coroutines.CoroutineContext, arg7: com.linkedin.android.rumclient.RUMClient | voyagerOrganizationDashDiscoverCardGroups.5c0f325b83aa7c200ce010d9feb3fef7 |
| [<init>](#396bd418f9cb9872) | arg0: com.linkedin.android.datamanager.CacheRepository, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: android.os.Bundle |  |
| [createGraphQLRequest$3](#c78b83a8c8d77230) | arg0: int, arg1: int, arg2: java.lang.String |  |
| [fetchDashOrganizationActors](#7b191b5b46d7629d) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [onLoadWithArgument](#4fa380556e6385c8) | arg0: java.lang.Object | voyagerOrganizationDashSuggestions.719fb2d0659c1625123d96e7daa2e6c3, voyagerOrganizationDashSuggestions.7f8b60928d513a4ca856debcb7d91959 |
| [onClick](#5accfb3bbd8f86d2) | arg0: android.view.View |  |
| [onClick](#692e224195dd9736) | arg0: android.view.View |  |
| [onClick](#11b54b0132e19e54) | arg0: android.view.View |  |
| [invoke](#ac88bba6388009c4) | arg0: java.lang.Object |  |
| [createGraphQLRequest$4](#b65e23e7f945c823) | arg0: int, arg1: int, arg2: java.lang.String |  |
| [<clinit>](#e2d1b5c34304b7df) |  | voyagerDashGeo.d261fb39d43bb07fd6faff4ddb5f4149, voyagerDashIndustries.ad76189b0faed1ba071972304276a343, voyagerEventsDashProfessionalEvents.740418900609a79f9218e3a843eb8b04, voyagerFeedDashOrganizationalPageAdminUpdates.2e2a29f5a3c3e4e1630888fae99c6b55, voyagerFeedDashOrganizationalPageAdminUpdates.92579966876f50879560a579f834cfce, voyagerFeedDashOrganizationalPageAdminUpdates.9f5cda76dffbc32a31825fd54dfeecf9, voyagerFeedDashOrganizationalPageUpdates.04904048d506402a9161bba5703d40d2, voyagerFeedDashOrganizationalPageUpdates.715954c3bd3002abc79e8708e3e07872, voyagerFeedDashOrganizationalPageUpdates.bcf33e9abb2f9dc08022368daf97c3db, voyagerFeedDashOrganizationalPageUpdates.def294ef4d8d43b7b53324bf739d00d3, voyagerFeedDashOrganizationalPageUpdates.e49a3ff9a21225486098b37f75e62ab5, voyagerFeedDashOrganizationalPageUpdates.fcfbcfea3cd19e909da038297dfae2c3, voyagerIdentityDashProfilePositions.e5cd3c0450224c5019714863c07fb27d, voyagerIdentityDashProfiles.b5f862ee6918ac8f993c02d1c125def5, voyagerIdentityDashProfiles.b72accdd6f31f264aff5dcf90de2535d, voyagerIdentityDashProfiles.f090b30e37159ec3207c6cddb0b675d3, voyagerJobsDashOrganizationWorkplacePolicies.a7381a48e819ba680e34542d2bd9b8aa, voyagerJobsTalentBrandDashOrganizationCommitments.e465857a3199c26bde4c920594390a08, voyagerMessagingDashMessengerMailboxCounts.d13b410ecb0fac47e2c3194061964156, voyagerOrganizationDashCompanies.2795b8923f52a9534d1d6d6b8454e1c6, voyagerOrganizationDashCompanies.58cc195bb6f3e7e73d6117d43245b6e9, voyagerOrganizationDashCompanies.6675f6fafb330eda065048dcef3b7320, voyagerOrganizationDashCompanies.7cf236d790d76f668f2cc5422e5e8e44, voyagerOrganizationDashCompanies.b2c9b85d2a6ac190afc97bd6474a0491, voyagerOrganizationDashCompanies.bbfd641f7fb8bbbbc7eff3fabf7fa08b, voyagerOrganizationDashDiscoverCardGroups.2b5cc9acd416cd3064955085c7edafb8, voyagerOrganizationDashDiscoverCardGroups.40da48a9854741e30153bfeccbf5460f, voyagerOrganizationDashDiscoverCardGroups.5c0f325b83aa7c200ce010d9feb3fef7, voyagerOrganizationDashEmployeeBroadcastHashtags.0d4041642e7652b56afe91b440d58cec, voyagerOrganizationDashEmployeeBroadcastHighlights.075c06a58e5b106d0b1ee7312a5d4981, voyagerOrganizationDashFollowers.205257cfbe73416a7ca847156f169d92, voyagerOrganizationDashFollowers.4d6f6dc2e0913e82503e3a4ec5f7758d, voyagerOrganizationDashFollowers.a4a25d1aa2815b3d939fd513414ca15c, voyagerOrganizationDashInformationCallout.884693fb43fcc03d9f1ec97a8b121fe6, voyagerOrganizationDashLeadAnalytics.a77cf317d588721877817a30ba05ba68, voyagerOrganizationDashLeadAnalytics.eab468b5fdeee65d884697c4d00f4d1c, voyagerOrganizationDashNotificationCards.65274c52b210b6b41f994a5ec7164e1e, voyagerOrganizationDashNotificationCounts.ac8587a582b5ee03864f00de7bf80845, voyagerOrganizationDashOnboardingItems.02acde300bae0195a1878de0853167b6, voyagerOrganizationDashOrgPageToEntityBlocks.12868ae36025a9d287bb0cc85c952029, voyagerOrganizationDashOrganizationAdministrators.387f55346526e4646d34f40be9ba67a9, voyagerOrganizationDashOrganizationAdministrators.743ac44d73fd630267bef25270d61b93, voyagerOrganizationDashOrganizationMetrics.3348dec0c1820c25789725ed6d00ed9a, voyagerOrganizationDashOrganizationPeopleGroupings.ecfa0f7788cd7c9e5ec96d991013827c, voyagerOrganizationDashOrganizationPostHighlightCards.2a4505daf395b86a1f10b0544022d1f9, voyagerOrganizationDashOrganizationRoleTypes.e7572f547c3b689a07ea989e802188e2, voyagerOrganizationDashOrganizationalPageAdminNavigation.87e91be039152b991f66b70a048469ce, voyagerOrganizationDashOrganizationalPageFollow.1e3d1091067bdce3672e661b56e40c42, voyagerOrganizationDashOrganizationalPageFollow.22b9e726f9c555b75a2c28a24f531c3b, voyagerOrganizationDashOrganizationalPageMenus.31567770777963b44473218857261c19, voyagerOrganizationDashOrganizationalPages.8f3ec16ce2a01ff05fd2e6fe7e688a1a, voyagerOrganizationDashOrganizationalPages.d8f85bcbb3759251055cc9ba82b3e9a6, voyagerOrganizationDashPageBadge.f98876f0daf131588c8d657be685d885, voyagerOrganizationDashPageMailbox.98c1ab5e4325446d6c2251a7c1499499, voyagerOrganizationDashPageMailbox.ac37bf42d0fa5658158fceec2b46be59, voyagerOrganizationDashPagesMessagingComposeViewContexts.9d4fa6e415f8f4df0fe46fef377ea548, voyagerOrganizationDashProductHelpfulPeople.0dada4c9d425e4463121e49bd118acc0, voyagerOrganizationDashProductHelpfulPeople.b1af91cfc992ba46d08c9f2a6f5fb566, voyagerOrganizationDashProductHelpfulPeople.c3e89cfc67ad48b818820ac34c35be8b, voyagerOrganizationDashProductIntegrations.89f7a8550dce6e894f5ad1604134f420, voyagerOrganizationDashProductIntegrations.cf1fb96a8b146a5b894afd8d2cb3a685, voyagerOrganizationDashProductUsageSurveys.8c409fa47661442c3fa2f5457dce4edf, voyagerOrganizationDashProductUsageSurveys.ac818b513b3ea888b81ffa08e83c2ed9, voyagerOrganizationDashProductUsageSurveys.c84045b672203c9f07ed926150cb4827, voyagerOrganizationDashProductUsageSurveys.df6b079477c4b784184741a004820435, voyagerOrganizationDashProducts.03ad04ed0fbb936cd682feeb1f139ad4, voyagerOrganizationDashProducts.4a72ef60f3c93ff63e75d675be992880, voyagerOrganizationDashProducts.84e433426a1b8da2e794077070ea47db, voyagerOrganizationDashProducts.e5cf1d78dcfc37323d5c3532be4c13bf, voyagerOrganizationDashSuggestedPageActionCards.8a1a04397c6209712c125589db3107c1, voyagerOrganizationDashSuggestedPageActionCards.e633c934968df799fa4b99b03b124917, voyagerOrganizationDashSuggestions.719fb2d0659c1625123d96e7daa2e6c3, voyagerOrganizationDashSuggestions.7f8b60928d513a4ca856debcb7d91959, voyagerOrganizationDashViewWrapper.4b15097539e1d556edb239f22043b85b, voyagerOrganizationDashWorkplaceHighlights.eedac0b4a01ada7fb42b3554edad6d16, voyagerRelationshipsDashCommunityInviteeSuggestions.f51c8a3ea83d33c18e369f03637ce436, voyagerSearchDashReusableTypeahead.3860e6ddb74e55616eff37780ce62b7d, voyagerSearchDashReusableTypeahead.8799bd799ed9255e26986489798c0c60 |
| [<init>](#4c890d60019f3f2c) |  |  |
| [adminCompany](#dceba74549dd4e6d) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationPermissionsForInput, arg1: java.lang.Integer, arg2: java.lang.Integer | voyagerOrganizationDashCompanies.37fb279ceee4faf3fb1134b344d884e7 |
| [adminOrganizationalPage](#9cd9efabe677a5d2) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationalPagePermissionsForInput | voyagerOrganizationDashOrganizationalPages.8f3ec16ce2a01ff05fd2e6fe7e688a1a |
| [companiesByUsingProduct](#c4ca931bfd92cc78) | arg0: java.lang.Integer, arg1: java.lang.Integer, arg2: java.lang.String | voyagerOrganizationDashCompanies.6675f6fafb330eda065048dcef3b7320 |
| [organizationAdminUpdatesByTimeRange](#d979ef5a41df58bf) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.merged.gen.common.TimeRangeForInput, arg2: java.lang.Integer | voyagerFeedDashOrganizationalPageAdminUpdates.9f5cda76dffbc32a31825fd54dfeecf9 |
| [organizationCompaniesByUniversalName](#af6a33b11cfc4d6c) | arg0: java.lang.String | voyagerOrganizationDashCompanies.976f24db278a8cdca745a9ffa432cd5f |
| [organizationEventList](#2087e344ed085a82) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.events.ProfessionalEventTimeBasedFilter, arg2: java.lang.Integer, arg3: java.lang.Integer | voyagerEventsDashProfessionalEvents.740418900609a79f9218e3a843eb8b04 |
| [organizationFullCompaniesById](#3ca6ea677585bf2e) | arg0: java.lang.String | voyagerOrganizationDashCompanies.a4c0f4a3a312e755a143f51001c950ab, voyagerOrganizationDashCompanies.aa595b0dc0999ef16ec56c32638091b3, voyagerOrganizationDashCompanies.c5edef435b8cd53a589a822a02bf0be6 |
| [organizationNotificationCountsByOrganization](#aa239593891c3dfb) | arg0: java.lang.Boolean, arg1: java.lang.String | voyagerOrganizationDashNotificationCounts.ac8587a582b5ee03864f00de7bf80845 |
| [organizationSearchMultiTypesTypeahead](#eed2424aaf6bdf6e) | arg0: java.lang.String, arg1: java.util.ArrayList | voyagerSearchDashReusableTypeahead.3860e6ddb74e55616eff37780ce62b7d |
| [organizationalPageMemberPosts](#83bec5608dc4aafa) | arg0: java.lang.String, arg1: java.lang.Integer, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.organizationfeed.OrganizationalPageFeedFilterType, arg3: java.lang.String, arg4: java.lang.Integer | voyagerFeedDashOrganizationalPageUpdates.def294ef4d8d43b7b53324bf739d00d3 |
| [organizationalPageUpdatesByEmployeeContentFeed](#60ef42917fdf3b82) | arg0: java.lang.String, arg1: java.lang.Integer, arg2: java.util.List, arg3: java.lang.Boolean, arg4: java.lang.String, arg5: java.lang.String, arg6: java.lang.Integer | voyagerFeedDashOrganizationalPageUpdates.bcf33e9abb2f9dc08022368daf97c3db |
| [updatesByAdminUseCase](#eff5eae8986007f0) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.feed.OrganizationalPageFeedUseCase, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationalPageUniqueIdentifierForInput, arg2: java.lang.Integer, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.Integer | voyagerFeedDashOrganizationalPageAdminUpdates.2e2a29f5a3c3e4e1630888fae99c6b55 |
| [invoke](#3b4157ef48a34191) | arg0: java.lang.Object |  |
| [<init>](#829d1713cf8b7801) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.pages.inbox.PagesInboxRepository, arg3: javax.inject.Provider, arg4: com.linkedin.android.pages.inbox.PagesInboxConversationListAppBarTransformer, arg5: com.linkedin.android.pages.inbox.PagesInboxEmptyStateTransformer, arg6: android.os.Bundle |  |
| [onLoadWithArgument](#791ec4ee6372e3aa) | arg0: java.lang.Object |  |
| [updateComposePageViewDataV2$default](#145a9aa2db6ec0fa) | arg0: com.linkedin.android.pages.inbox.PagesInboxConversationStarterFeature, arg1: com.linkedin.android.architecture.data.Resource, arg2: com.linkedin.android.architecture.data.Resource, arg3: int |  |
| [<init>](#60152ad539971940) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: com.linkedin.android.pages.inbox.PagesInboxRepository, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: int |  |
| [<init>](#cf14c4d0b8c8b6d2) | arg0: com.linkedin.android.pages.inbox.PagesInboxRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#537b7be2652404e8) |  | voyagerMessagingDashMessengerMailboxCounts.d13b410ecb0fac47e2c3194061964156, voyagerOrganizationDashPageMailbox.c37d6e062ed33b8df3796c2e05cec924, voyagerOrganizationDashPagesMessagingComposeViewContexts.9d4fa6e415f8f4df0fe46fef377ea548 |
| [fetchPageInboxByUrn](#0a5da3b8625b5a31) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String |  |
| [onLoadWithArgument](#2d795c12445db9dc) | arg0: java.lang.Object |  |
| [onClick](#79c17d5d8291fb87) | arg0: android.view.View |  |
| [inflateContainer](#258737105b85f155) | arg0: android.view.View, arg1: android.view.LayoutInflater |  |
| [<init>](#d0977391b3166034) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.messaging.repo.sdk.VoyagerMailboxConfigProvider, arg4: com.linkedin.android.pages.inbox.PagesInboxRepository, arg5: com.linkedin.android.pages.inbox.conversationsearch.PagesMessagingSearchFilterPillListTransformer |  |
| [updateEdgeSetting](#17776064afdb8f4b) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.edgesetting.EdgeSetting, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.edgesetting.EdgeSetting, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d556c51d6860a2a1) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.pages.PagesContentSeriesRepository, arg4: com.linkedin.android.pages.member.home.PagesHomeNewsletterTransformer |  |
| [invoke](#ae93c2b90ac202c0) | arg0: java.lang.Object |  |
| [<init>](#73948ee3605c1950) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg4: com.linkedin.android.pages.member.about.PagesAboutTabTransformer, arg5: com.linkedin.android.rumclient.RumSessionProvider, arg6: com.linkedin.android.rumclient.RUMClient |  |
| [createGraphQLRequest$5](#d9f105682dec8f27) | arg0: int, arg1: int, arg2: java.lang.String |  |
| [safeModelUpdated](#6d8e6eb66b41bbdb) | arg0: com.linkedin.data.lite.DataTemplate |  |
| [onClick](#b4b0eb56c3c0af60) | arg0: android.view.View |  |
| [onLoadWithArgument](#99f379c3e6252676) | arg0: java.lang.Object |  |
| [inflateContainer](#20b7794c62a4ed25) | arg0: android.view.View, arg1: android.view.LayoutInflater |  |
| [<init>](#5028f4d72a959789) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.infra.shared.MemberUtil, arg3: com.linkedin.android.pages.member.PagesViewerOptRepository, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: com.linkedin.android.pages.member.PagesViewerOptLegoTransformer |  |
| [<init>](#658c602b1403d4e1) | arg0: android.view.ContextThemeWrapper |  |
| [<init>](#35e2dca5dd8244e9) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.pages.organization.OrganizationCommitmentsRepository, arg4: com.linkedin.android.pages.member.about.PagesAboutCommitmentsCardTransformer, arg5: com.linkedin.android.rumclient.RumSessionProvider, arg6: com.linkedin.android.rumclient.RUMClient |  |
| [<init>](#34723784d77fa2e1) | arg0: com.linkedin.android.infra.network.I18NManager, arg1: com.linkedin.android.infra.di.util.Reference, arg2: com.linkedin.android.infra.webviewer.WebRouterUtil, arg3: com.linkedin.android.litrackinglib.metric.Tracker |  |
| [invoke](#316c42acf7dccf4c) | arg0: java.lang.Object |  |
| [<init>](#b331a90f960e6a19) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.pages.organization.WorkplacePolicyRepository, arg4: com.linkedin.android.pages.member.about.PagesAboutWorkplacePolicyTransformer, arg5: com.linkedin.android.rumclient.RumSessionProvider, arg6: com.linkedin.android.rumclient.RUMClient |  |
| [onMenuPopupClick](#c76968d31edd7505) | arg0: android.view.View, arg1: java.lang.Object, arg2: com.linkedin.android.infra.ui.popupmenu.MenuPopupActionModel |  |
| [onClick](#f29829d7486bdf67) | arg0: android.view.View |  |
| [fetchOrganizationalPageFeedDash](#2b7d5bcd0467b130) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#32d6d1b35e989d91) | arg0: kotlin.coroutines.CoroutineContext, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: android.os.Bundle, arg4: com.linkedin.android.pages.organization.OrganizationUpdatesV2Repository, arg5: com.linkedin.android.pages.member.employee.PagesEmployeeBroadcastCarouselTransformer | voyagerFeedDashOrganizationalPageUpdates.fcfbcfea3cd19e909da038297dfae2c3 |
| [<init>](#f42ff3f5a6770db2) | arg0: kotlin.coroutines.CoroutineContext, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: android.os.Bundle, arg4: com.linkedin.android.rumclient.RUMClient, arg5: com.linkedin.android.rumclient.RumSessionProvider, arg6: com.linkedin.android.pages.member.employee.PagesDashMemberEmployeeHomeInformCarouselTransformer, arg7: com.linkedin.android.pages.organization.OrganizationEmployeesFlowRepository | voyagerOrganizationDashWorkplaceHighlights.eedac0b4a01ada7fb42b3554edad6d16 |
| [<init>](#1438531c353326d0) | arg0: kotlin.coroutines.CoroutineContext, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: android.os.Bundle, arg4: com.linkedin.android.pages.organization.OrganizationUpdatesV2Repository, arg5: com.linkedin.android.pages.member.employee.PagesEmployeeBroadcastCarouselTransformer |  |
| [getDetourPreview](#e9766aac98820259) | arg0: org.json.JSONObject |  |
| [setUp$2](#ea3d16e8daad051f) |  |  |
| [onRefresh](#0fb2b45c76007e9a) |  |  |
| [onClick](#45d5b15998c61f27) | arg0: android.view.View |  |
| [attachViewData](#32fd486b7d81c36f) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [onBind](#284e1d584b4b2607) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [setUp](#912c8ae12e75c7c8) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationProduct |  |
| [createMicroSurveyInfoBottomSheetBundle](#5ab5d848cf6b1af3) |  |  |
| [transform](#804328c08ab433cd) | arg0: java.lang.Object |  |
| [onClick](#86f817a54b0b553e) | arg0: android.view.View |  |
| [navigateToArticle](#270aa6b74aef2426) |  |  |
| [onViewCreated](#44d6e1d54fa314d4) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [submitProductSkillDash](#dddfd0fb7d9ce276) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [<init>](#4c29aa09286dde42) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String |  |
| [onClick](#7b45293cdc354a0a) | arg0: android.view.View |  |
| [deleteRecommendation](#c9c17495a08c6d23) | arg0: com.linkedin.android.pegasus.gen.common.Urn | MARKETPLACES_MARKETPLACE_REVIEWS |
| [setUp](#f37c6304e3e6f176) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationProduct |  |
| [onClick](#a4e83b704d332b5f) | arg0: android.view.View | MARKETPLACES_SERVICE_QUESTIONNAIRE |
| [<init>](#43628e1007f61f64) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg4: com.linkedin.android.pages.PagesDashRequestAdminAccessRepository, arg5: com.linkedin.consistency.ConsistencyManager, arg6: com.linkedin.android.pages.member.requestadminaccess.PagesDashRequestAdminAccessTransformer, arg7: com.linkedin.android.infra.savedstate.SavedState |  |
| [<init>](#54636ab74951af24) | arg0: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.lang.String, arg5: int, arg6: com.linkedin.android.tracking.v2.event.PageInstance | voyagerDashGeo.d261fb39d43bb07fd6faff4ddb5f4149, voyagerDashIndustries.ad76189b0faed1ba071972304276a343 |
| [getAggregateRequestBuilder](#3f5643fab53d2a2a) |  | MUX |
| [parseAggregateResponse](#ad2d7bf57b6e9043) | arg0: java.util.Map |  |
| [<init>](#96b036d166fef28f) | arg0: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: int |  |
| [<init>](#12dec602c18fa919) | arg0: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [<init>](#e9a3ddeff17e3707) | arg0: com.linkedin.android.pages.organization.CompanyRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#826fb26fd462ab2a) |  | voyagerOrganizationDashCompanies.03060bbfd12e3c64fd08e6870bb83b07, voyagerOrganizationDashCompanies.10d564f5f29a55c507908e931fc0fe4e, voyagerOrganizationDashCompanies.33fb4318d98a2d8549b6fe6dabf3684a, voyagerOrganizationDashCompanies.3e2209e1214aaf1520cfecc6b80aeddd, voyagerOrganizationDashCompanies.4cf2c553b497d8e809a8c168aacefb9f, voyagerOrganizationDashCompanies.e149d9186bcab95483b6fc09aebfcac2, voyagerOrganizationDashProducts.05c6c4aff69b9c723c3ec8070cdd8fca |
| [fetchCompanyAdminEditAggregateResponseById](#75ba920c1b2d6ec8) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: boolean, arg3: int |  |
| [fetchDashCompany](#f87a1abaf8da91f1) | arg0: java.lang.String, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchDashCompanyById](#116d830e9d599d00) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String |  |
| [fetchDashCompanyByIdWithRumSessionId](#f04b17731ff093af) | arg0: java.lang.String, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [build](#37da98d77efe649e) |  |  |
| [fetchOrganizationEvents](#6dfd44d66b5a220c) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.events.ProfessionalEventTimeBasedFilter, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.architecture.clearable.ClearableRegistry |  |
| [fetchPagedOrganizationEvents](#36f39336e7c75a59) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.events.ProfessionalEventTimeBasedFilter, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.architecture.clearable.ClearableRegistry |  |
| [onLoadWithArgument](#ff604287c19f6bb6) | arg0: java.lang.Object |  |
| [<init>](#7261ae7c070acbdd) | arg0: com.linkedin.android.pages.organization.OrganizationLocationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: int |  |
| [getDataManagerRequest](#6c4dd06f342f7cdf) |  | voyagerOrganizationDashCompanies.84e64c2fcc82449744a4421788777398, voyagerOrganizationDashCompanies.e9ac5ff28d0c15783e64e77874a7dfce |
| [fetchReusableCardGroup](#149e8a0583372278) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata | voyagerOrganizationDashDiscoverCardGroups.2b5cc9acd416cd3064955085c7edafb8 |
| [<init>](#f3db911d8f456441) | arg0: com.linkedin.android.pages.orgpage.components.gaiFeedback.PagesGAIFeedbackFormPresenter, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder[] |  |
| [onClick](#d133e0985735dd2d) | arg0: android.view.View |  |
| [apply](#f00c2e9d4662eb1e) | arg0: java.lang.Object |  |
| [<init>](#a10646d940a3d1a4) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.pages.organization.CompanyRepositoryImpl |  |
| [fetchView](#4d4ff10e8afc4de1) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.pages.ViewContext, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.architecture.clearable.ClearableRegistry, arg4: int, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.AnalyticsFilterQueryForInput |  |
| [getRequestForPage](#8475af431a2d3edc) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerOrganizationDashFollowers.4d6f6dc2e0913e82503e3a4ec5f7758d, voyagerOrganizationDashProductHelpfulPeople.0dada4c9d425e4463121e49bd118acc0, voyagerOrganizationDashProductHelpfulPeople.b1af91cfc992ba46d08c9f2a6f5fb566, voyagerOrganizationDashProductHelpfulPeople.c3e89cfc67ad48b818820ac34c35be8b, voyagerOrganizationDashProductIntegrations.89f7a8550dce6e894f5ad1604134f420, voyagerOrganizationDashProductIntegrations.cf1fb96a8b146a5b894afd8d2cb3a685, voyagerOrganizationDashProducts.4a72ef60f3c93ff63e75d675be992880 |
| [<init>](#1f2d644daca44d36) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#a2af98897bb297cc) | arg0: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#3c518b39a3eb0156) | arg0: java.lang.String, arg1: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#2b3a1a0f6a010e33) |  | voyagerOrganizationDashProducts.03ad04ed0fbb936cd682feeb1f139ad4, voyagerOrganizationDashProducts.e5cf1d78dcfc37323d5c3532be4c13bf |
| [fetchProductByUrn$default](#29a222c31dffd17e) | arg0: com.linkedin.android.pages.productmarketplace.OrganizationProductDashRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [saveProductUserResponse](#5b9156e6c1a9eab2) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: boolean |  |
| [<init>](#2823b9ab8d7e440a) | arg0: java.lang.String, arg1: com.linkedin.android.pages.productmarketplace.ProductRecommendationRepository, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#a03123937b050511) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pages.productmarketplace.ProductRecommendationRepository, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [getDataManagerRequest](#32a6c4b7e9d6b72d) |  | voyagerMarketplacesDashProductReviewForm.a50bb8c807f55aa3282c3a3a2aaea18c |
| [getRequest](#2e35153cf84545d0) | arg0: java.lang.String | voyagerOrganizationDashOrganizationalPages.d8f85bcbb3759251055cc9ba82b3e9a6 |
| [onClick](#7cbe481ecdc0b7a8) | arg0: android.content.DialogInterface, arg1: int |  |
| [<clinit>](#a0adf3bdc35f615f) |  |  |
| [getDataBinder](#607ef24b8ea4c67f) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#69aa3b269745cf62) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |
| [internalGetViewDataBinding0$13](#5e85155ece5ea020) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding1$13](#083cd8750b95d165) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding2$6](#e62fcfa3285d5fab) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding3$4](#10e65c71887110da) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding4$3](#bf288294b83f9985) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [<clinit>](#1e495a9ccf4ec49d) |  |  |
| [getDataBinder](#1218a09940cc5236) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [onChanged](#1acbd071a0784402) | arg0: java.lang.Object |  |
| [organizationEmailVerifications](#21420385da088969) | arg0: java.lang.String, arg1: java.lang.String |  |
| [onKey](#62ae76f37399eea3) | arg0: android.view.View, arg1: int, arg2: android.view.KeyEvent |  |
| [<init>](#0ead1380155d357f) | arg0: com.linkedin.android.pages.workemail.WorkEmailInputPresenter, arg1: com.linkedin.android.pages.view.databinding.WorkEmailInputBinding, arg2: com.linkedin.android.litrackinglib.metric.Tracker, arg3: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder[] |  |
| [onClick](#00fadfeed99d4774) | arg0: android.view.View |  |
| [<init>](#68eb516fb1a50480) | arg0: com.linkedin.android.pages.workemail.WorkEmailInputPresenter, arg1: com.linkedin.android.pages.view.databinding.WorkEmailInputBinding, arg2: com.linkedin.android.litrackinglib.metric.Tracker, arg3: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder[] |  |
| [onClick](#7981ffea363740b4) | arg0: android.view.View |  |
| [<init>](#d3ecce985ab890bb) | arg0: org.json.JSONObject, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pages.workemail.WorkEmailRepository, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String, arg5: int |  |
| [getDataManagerRequest](#52c3bf36db05cf8f) |  | HIRING_DASH_ORGANIZATION_EMAIL_VERIFICATION, HIRING_DASH_ORGANIZATION_MEMBER_VERIFICATION |
| [onCreate](#a0eac6e01b5325b0) | arg0: android.os.Bundle |  |

<a id="f13cd1137cc04b90"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/DebounceLiveData$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/AllRelevantAndSummaryInvitationsResponse;`, `Lcom/linkedin/android/notifications/NotificationsHomeRepository$Argument;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Storyline;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPill$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Role;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationsSummary;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/premium/analytics/view/FilterClusterViewData;`. See the model inventory for field types.

<a id="3f7c47dac34f6d25"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/OrganizationActorDataManager$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/careers/shared/DataManagerAggregateRequestProvider;Lcom/linkedin/android/careers/shared/requestconfig/RequestConfig;)V
```


<a id="c1606294231c6d5d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/OrganizationActorDataManager$1;-><init>(Lcom/linkedin/android/pages/OrganizationActorDataManager;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPermissionsForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPagePermissionsForInput;)V
```


<a id="522257c3af2ff1a6"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/OrganizationActorDataManager$1;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/LinkedHashMap;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="658186b1ed5f64ad"></a>

## getAggregateRequestBuilder

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/pages/OrganizationActorDataManager$1;->getAggregateRequestBuilder()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```


<a id="d18995511b006f5d"></a>

## parseAggregateResponse

DEX: `classes3.dex`. Return: `com.linkedin.android.infra.AggregateResponse`.

```text
Lcom/linkedin/android/pages/OrganizationActorDataManager$1;->parseAggregateResponse(Ljava/util/Map;)Lcom/linkedin/android/infra/AggregateResponse;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`. See the model inventory for field types.

<a id="79bfec4ffac5e72c"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(ILcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/Object;Ljava/lang/Object;)V
```


<a id="7d4b864b341f6f5f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadQueryForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d9bab8ea8b49e90b"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/notifications/NotificationSettingsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="4574a6292200e468"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/notifications/NotificationsRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Landroid/net/Uri;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="34255120fe816f26"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/notifications/optin/EdgeSettingsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="c75723e77ee86fce"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/notifications/ratetheapp/RateTheAppRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/voyager/common/RTAFeedback;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="89febc195273628b"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/PagesAnalyticsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/merged/gen/common/TimeRangeForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="ba65a1a322693611"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/PagesAnalyticsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/merged/gen/common/ClosedTimeRangeForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d3f4851e6ccde5dc"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/PeopleExplorerRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/List;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="878616c55e0ec9f1"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/admin/OrganizationLeadAnalyticsRepository;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="b2c9b0913af70af6"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/admin/PagesAdminNotificationsRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Landroid/net/Uri;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="2b101264188b9072"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/admin/PagesDashAdminRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3761fbb8da9cd156"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/admin/shareActor/OrganizationActorRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPermissionsForInput;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="1bb4c886fbaf04b9"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/organization/OrganizationEventRepo;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventTimeBasedFilter;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="b5c3be3c04e6bdd4"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pages/organization/OrganizationReusableCardRepository;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="a4a8f77a5aa42b8d"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/inbox/PagesInboxSettingsRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="44e7c74efa6e6a83"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancelFlowContextForInput;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="c0f614a3ac88cd65"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/json/JSONObject;)V
```


<a id="8fca63641318d197"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/premium/uam/chooser/PremiumSurveyRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumSurveyFeedbackForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/chromium/net/impl/zzcv;)V
```


<a id="d72b994cbe7dabf4"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/premium/uam/chooser/PremiumSurveyRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/chromium/net/impl/zzcv;)V
```


<a id="66ce81b2a9e06c45"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/premium/uam/webviewer/PremiumFeatureAccessRepository;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="f6dcc0253e7dd38d"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/premium/uam/welcomeflow/DashWelcomeFlowCardsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d192b463b8116a4e"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/premium/value/business/bookingEvent/BookingEventSetupRepository;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="b829b7a476e8ce9a"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/premium/value/business/customButton/PremiumCustomButtonFormRepository;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/custombutton/ViewType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="12da5655edd0ff8a"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/premium/value/business/generatedSuggestion/ProfileGeneratedSuggestionRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileField;Ljava/util/List;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="a4e7dfa137fe0e0f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="ca9f1655f9f05ac2"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/admin/PagesDashAdminRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="515753cbe36dc946"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;-><init>(Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/pages/PagesDashRequestAdminAccessRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="241f2e2052df3bba"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `assessment` | `register:v14` | Unknown |
| `types` | `register:v13` | Unknown |
| `profileField` | `register:v13` | Unknown |
| `experiencePayload` | `register:v3` | Unknown |
| `formInputs` | `toFormElementInputForInputList(register:v13)` | Unknown |
| `viewType` | `register:v15` | Unknown |
| `formElementInputs` | `toFormElementInputForInputList(register:v15)` | Unknown |
| `vieweeCompanyUrn` | `toString(register:v13)` | Unknown |
| `vieweeProfileUrn` | `register:v14` | Unknown |
| `productUrn` | `register:v14` | Unknown |
| `utype` | `register:v13` | Unknown |
| `companyUrn` | `register:v14` | Unknown |
| `featureAccessUrn` | `register:v15` | Unknown |
| `surveyFeedback` | `register:v14` | Unknown |
| `cancelFlowContext` | `register:v14` | Unknown |
| `commerceContractUrn` | `toString(register:v13)` | Unknown |
| `organizationProductStates` | `register:v15` | Unknown |
| `token` | `register:v14` | Unknown |
| `organizationalPageUrn` | `toString(register:v13)` | Unknown |
| `context` | `register:v15` | Unknown |
| `creativeUrn` | `register:v14` | Unknown |
| `organizationUrn` | `register:v15` | Unknown |
| `groupingTypes` | `register:v13` | Unknown |
| `profiles_count` | `valueOf(5)` | Unknown |
| `timeRange` | `register:v13` | Unknown |

Central routes: `ORGANIZATION_ADMINISTRATORS_DASH`, `PAGES_MESSAGING_INBOX_UPDATE`, `PREMIUM_SURVEY`.
Persisted queries: `voyagerIdentityDashProfileGeneratedSuggestions.81d856dda64e95d01874041c307b6538`, `voyagerOrganizationDashDiscoverCardGroups.40da48a9854741e30153bfeccbf5460f`, `voyagerOrganizationDashLeadAnalytics.eab468b5fdeee65d884697c4d00f4d1c`, `voyagerOrganizationDashOrganizationMetrics.3348dec0c1820c25789725ed6d00ed9a`, `voyagerOrganizationDashOrganizationPeopleGroupings.ecfa0f7788cd7c9e5ec96d991013827c`, `voyagerOrganizationDashPageBadge.f98876f0daf131588c8d657be685d885`, `voyagerOrganizationDashProducts.84e433426a1b8da2e794077070ea47db`, `voyagerPremiumDashBookingEventSetupViews.3f31883d7a691fbd75f600af5dccce0c`, `voyagerPremiumDashCustomButtonFormViews.81b0571e5c2f8ff1a56aa6c2313bfeba`, `voyagerPremiumDashFeatureAccess.f265e983295f783985c11ac56cee4671`, `voyagerPremiumDashInterviewPrepLearningContent.b26e479924f7bc94671be26a73e27ff6`, `voyagerPremiumDashPremiumCancelFlow.4c04887f53f1bca3360e87ffb1efccf3`, `voyagerPremiumDashPremiumSurveyFeedback.6cbf1c64854a9189d04924f3c8103d83`, `voyagerPremiumDashPremiumWelcomeFlow.e3c3ad96c5acb33403166f916270998c`, `voyagerPremiumDashUpsellSlotContent.97f8b341a6da9bb7e69f66138c58a696`, `voyagerPremiumDashUpsellSlotContent.ea342117ee70d57b502758be055265dd`.
Response fields: `doGenerateLeadsReportForCreativeOrganizationDashLeadAnalytics`, `doRequestCancellationPremiumDashPremiumCancelFlow`, `doSubmitFormPremiumDashBookingEventSetupViews`, `doSubmitSurveyFeedbackPremiumDashPremiumSurveyFeedback`, `identityDashProfileGeneratedSuggestionsByProfileField`, `organizationDashDiscoverCardGroupsByAllCardsFromGroup`, `organizationDashOrganizationMetricsByOrganization`, `organizationDashOrganizationPeopleGroupingsByGroupingTypes`, `organizationDashPageBadgeByOrganizationAndContext`, `organizationDashProductsByOrganization`, `premiumDashCustomButtonFormViewsByGoalConfiguration`, `premiumDashFeatureAccessByCompany`, `premiumDashInterviewPrepLearningContentByAssessment`, `premiumDashPremiumWelcomeFlow`, `premiumDashUpsellSlotContentByPage`, `premiumDashUpsellSlotContentByViewee`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileGeneratedSuggestion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileGeneratedSuggestionCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationMetrics;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPeopleGrouping;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PageBadge;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/templates/CardGroup;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccess;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/bookingevents/BookingEventSetupActionResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancelFlowConfirmation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancellationResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/custombutton/CustomButtonFormView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/InterviewPrepLearningContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/welcome/PremiumWelcomeFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/restli/common/EmptyRecord;`. See the model inventory for field types.

<a id="7a8f43ceb3ab2839"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="8421923adbe008f5"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="ab07aa14ce8ad035"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/mynetwork/cohorts/CohortsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="3735f7a62c02986b"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/mynetwork/heathrow/HeathrowOrganizationProfileRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="55f8e6f88d54e0f9"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/news/rundown/RundownRepository;ILcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="95196858c9c8470f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/news/storyline/StorylineRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="69b757c1863fc3ba"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/PagesAnalyticsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="ec254fad17397a58"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/admin/PagesAdminNotificationsRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f77b6e732a3edc6f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/admin/PagesNewsletterRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="22013a8f4def8ecd"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/admin/competitor/PagesCompetitorAnalyticsEditRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="ce90e250c25fd873"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/admin/manageadmin/PagesManageIntegrationsRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="c6469542cb7fb77e"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/member/PagesViewerOptRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="e2414987b16c4f08"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/organization/OrganizationLeadGenFormRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="1125b59bb796b6d9"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/organization/OrganizationLeadGenFormRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="2e80e0bbdd36834d"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/organization/OrganizationPageOnboardingPromosRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="92c3033ab63fd648"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/organization/PagesDashSimilarCompaniesRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="e8e9aaf65ac66b00"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/organization/WorkplacePolicyRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="8a9a81b3d50dbd31"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/orgpage/navigation/PagesMenusRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="bf6922b3cab2ba92"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="9dfaf264e86cbd46"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pages/productmarketplace/ProductRecommendationRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3c351e3623643672"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Skill;Lcom/linkedin/android/pages/organization/ProductSkillsRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="6dd067ae01301511"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="58f932267895b5b5"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/member/PagesEdgeSettingRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3433a1c7640c2654"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="6bef1e5b82b35c39"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pages/organization/PagesDashSimilarCompaniesRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="ab6a9956294abd8f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Ljava/lang/String;Lcom/linkedin/android/pages/orgpage/navigation/PagesAdminNavRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="55414716eda657ff"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/PagesContentSeriesRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="4630c1c310ffdecc"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;-><init>(Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/productmarketplace/ProductRecommendationRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="25d0db92688c734b"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `formElementInputs` | `toFormElementInputForInputList(register:v7)` | Unknown |
| `organizationalPageMenuUrn` | `toString(register:v7)` | Unknown |
| `organizationalPage` | `toString(register:v7)` | Unknown |
| `organizationID` | `field:Lcom/linkedin/android/pages/orgpage/navigation/PagesAdminNavRepository;->pagesPemTracker Lcom/linkedin/android/pages/PagesPemTracker;` | Unknown |
| `isAdminView` | `field:Ljava/lang/Boolean;->FALSE Ljava/lang/Boolean;` | Unknown |
| `universalName` | `leadGenFormById(field:Lcom/linkedin/android/pages/organization/OrganizationLeadGenFormRepository;->revenueGraphQLClient Lcom/linkedin/android/revenue/graphql/RevenueGraphQLClient;,toString(generateRequestBuilder(field:Lcom/linkedin/android/pages/organization/OrganizationPageOnboardingPromosRepository;->pagesGraphQLClient Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;,m(field:Lcom/linkedin` | Unknown |
| `roleState` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/RoleState;->REQUESTED Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/RoleState;` | Unknown |
| `roles` | `singletonList(field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Role;->DIRECT_SPONSORED_CONTENT_POSTER Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Role;)` | Unknown |
| `actorTypes` | `singletonList(field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationAdministratorActorType;->EXTERNAL_SYSTEM Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationAdministratorActorType;)` | Unknown |

Central routes: `IDENTITY_NORMALIZED_PROFILES`, `ME_FEED_CARDS`, `NOTIFICATION_EDGE_SETTING`, `ORGANIZATION_DASH_SUGGESTIONS`, `ORGANIZATION_PRODUCT_MARKETPLACE_REVIEW_FORM`, `ORGANIZATION_PRODUCT_MICRO_SURVEY`, `PAGES_RESTRICTION_DELETE`, `PROFILE_DASH_SKILLS`, `PUBLISHING_DASH_CONTENT_SERIES`, `RELATIONSHIPS_COHORTS`.
Persisted queries: `voyagerIdentityDashProfilePositions.e5cd3c0450224c5019714863c07fb27d`, `voyagerIdentityDashProfiles.b72accdd6f31f264aff5dcf90de2535d`, `voyagerJobsDashOrganizationWorkplacePolicies.a7381a48e819ba680e34542d2bd9b8aa`, `voyagerJobsTalentBrandDashOrganizationCommitments.e465857a3199c26bde4c920594390a08`, `voyagerOrganizationDashCompanies.2795b8923f52a9534d1d6d6b8454e1c6`, `voyagerOrganizationDashCompanies.6fa20f2948712b1465b23e23de3eab7c`, `voyagerOrganizationDashCompanies.7b4a3a9e37023106cf3e3e4a9beb3664`, `voyagerOrganizationDashCompanies.98f469f74fbe9c60c2a041228151c4fd`, `voyagerOrganizationDashCompanies.b2c9b85d2a6ac190afc97bd6474a0491`, `voyagerOrganizationDashOnboardingItems.02acde300bae0195a1878de0853167b6`, `voyagerOrganizationDashOrganizationAdministrators.743ac44d73fd630267bef25270d61b93`, `voyagerOrganizationDashOrganizationPostHighlightCards.2a4505daf395b86a1f10b0544022d1f9`, `voyagerOrganizationDashOrganizationalPageAdminNavigation.1f999628c8decc62bd1ef78692bd37ee`, `voyagerOrganizationDashOrganizationalPageMenus.31567770777963b44473218857261c19`, `voyagerOrganizationDashProductUsageSurveys.c84045b672203c9f07ed926150cb4827`.
Response fields: `doSaveOrganizationDashProductUsageSurveys`, `identityDashProfilePositionsByViewee`, `identityDashProfilesById`, `jobsDashOrganizationWorkplacePoliciesByUniversalName`, `jobsTalentBrandDashOrganizationCommitmentsByOrganization`, `organizationDashCompaniesByUniversalName`, `organizationDashOnboardingItemsByOrganization`, `organizationDashOrganizationAdministratorsByRoles`, `organizationDashOrganizationPostHighlightCardsByTrendingCompetitorPostsByOrganization`, `organizationDashOrganizationalPageAdminNavigationByOrganizationalPage`, `organizationDashOrganizationalPageMenusById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Position;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/organization/OrganizationWorkplacePolicy;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OnboardingItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationAdministrator;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationAdministratorActorType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPostHighlightCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Role;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/RoleState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/navigation/OrganizationalPageAdminNavigation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/navigation/OrganizationalPageMenu;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/ContentSeries;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/OrganizationCommitments;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/BooleanActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/deco/identity/normalizedprofile/shared/HeathrowOrganizationProfile;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntityCohort;`. See the model inventory for field types.

<a id="5618ea491130c9fd"></a>

## onNetworkResult

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$2;->onNetworkResult(Lcom/linkedin/android/architecture/data/Resource;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntityCohort;`. See the model inventory for field types.

<a id="51e8ac0aa7fe02a5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/mynetwork/invitations/InvitationsDashRepositoryImpl;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="657eb14065de31a3"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/infra/lix/LixHelper;Lorg/chromium/net/impl/zzdw;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/premium/analytics/SurfaceType;)V
```


<a id="33d5e981f3532870"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/notifications/multisetting/NotificationsMultiSettingRepository;Ljava/util/ArrayList;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/MultiSettingUseCase;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="a6cd44e293875bc6"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/notifications/push/NotificationsPushRegistrationRepository;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="10a5c65a0f40f7b5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/pages/PagesAnalyticsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/merged/gen/common/ClosedTimeRangeForInput;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="07573bbcacc8bf38"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/pages/admin/manageadmin/PagesManageIntegrationsRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/RoleState;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3ec1fa003f3bb1bc"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="ea692fec086a33b7"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/premium/analytics/card/AnalyticsCardRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/util/ArrayList;Lcom/linkedin/android/search/filters/SearchFiltersMap;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/premium/analytics/SurfaceType;)V
```


<a id="88b1bdad2bcf38a7"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/premium/analytics/export/AnalyticsExportRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/chromium/net/impl/zzdw;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/premium/analytics/SurfaceType;)V
```


<a id="efa48a36e081dae8"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/profile/completionhub/PCHubRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="e8bab9e5736eb361"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/profile/components/VerificationsComponentRepositoryImpl;Ljava/lang/String;Ljava/util/List;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerificationUseCase;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="ed32810d2c3df698"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/profile/components/topvoice/ProfileTopVoiceRepository;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="673040db3fc7ca97"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/util/List;Lcom/linkedin/gen/avro2pegasus/events/common/identity/ProfileFormEntryPoint;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="8d5cf25d917f2867"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/profile/edit/builder/ProfileBuilderRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/profilebuilder/ProfileBuilderExperienceStatusOption;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="7dff8e5a5dbeab6a"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/profile/toplevel/ProfileSubscriptionRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;)V
```


<a id="cd79d167050487a5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/search/coach/SearchMentionsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9e1e2ed8621d44cf"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/search/serp/SearchResultsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;)V
```


<a id="9a3528d076f0ef81"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/sharing/framework/UGCPostRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareLifeCycleState;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="e7255818da6c5b37"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/sharing/framework/repost/RepostRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/repost/Repost;Landroidx/collection/ArrayMap;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="142e373bd44ae5e1"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/sharing/framework/WritingAssistantRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="f05fd8360639e8cc"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/trust/reporting/ReportingFormPageRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/semaphore/ContentSource;)V
```


<a id="f1c55c84e384e610"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/typeahead/cluster/TypeaheadClusterRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/ArrayList;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/typeahead/TypeaheadRouteParams;)V
```


<a id="526413fc19fe3aa4"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Lcom/linkedin/android/typeahead/messaging/MessagingDashTypeaheadRepository;Ljava/util/ArrayList;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="18d25d72f8fcb370"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/notifications/badger/BadgerRepository;Lcom/linkedin/android/l2m/badge/BadgeType;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="69051c3f32b9ce69"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Ljava/lang/String;Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleUpdateRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="38e714c58e57feb5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/notifications/push/NotificationsPushRegistrationRepository;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="2d8027b0eab7598b"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;-><init>(Ljava/lang/String;Lcom/linkedin/android/typeahead/sharing/TypeaheadSharingMentionsRepository;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/typeahead/TypeaheadRouteParams;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="c7bb98c6b4524e60"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `groupUrn` | `register:v15` | Unknown |
| `count` | `register:v3` | Unknown |
| `prependEntityUrns` | `register:v4` | Unknown |
| `clusters` | `register:v11` | Unknown |
| `resourceKey` | `toString(register:v15)` | Unknown |
| `shareLifecycleState` | `register:v11` | Unknown |
| `coachFeedUrn` | `new:Lcom/linkedin/android/pegasus/gen/common/JsonModel;` | Unknown |
| `sessionId` | `register:v11` | Unknown |
| `interactionId` | `register:v15` | Unknown |
| `currentSectionUrn` | `register:v3` | Unknown |
| `experienceStatusOption` | `register:v11` | Unknown |
| `positionTitleUrn` | `register:v4` | Unknown |
| `initialFlowEntryPoint` | `register:v4` | Unknown |
| `notificationType` | `register:v15` | Unknown |
| `skillUrns` | `register:v14` | Unknown |
| `emailAddress` | `generateRequestBuilder(register:v3,register:v5)` | Unknown |
| `companyUrn` | `register:v0` | Unknown |
| `expandedSectionUrn` | `register:v13` | Unknown |
| `edgeInsightsAnalyticsCardUrns` | `field:Lcom/linkedin/android/profile/completionhub/PCHubRepository;->pemTracker Lcom/linkedin/android/pem/PemTracker;` | Unknown |
| `query` | `register:v3` | Unknown |
| `organizationId` | `companyIdToDashUrn(register:v2)` | Unknown |
| `organizationRoleUpdates` | `singletonList(build(register:v3))` | Unknown |
| `settingEntityUrns` | `register:v11` | Unknown |
| `profileId` | `register:v2` | Unknown |
| `organization` | `register:v2` | Unknown |
| `timeRange` | `register:v11` | Unknown |

Central routes: `COMPANY_DASH`, `FEED_REPOSTS`, `TRUST_DASH_CONTENT_REPORTING_FORM`, `WRITING_ASSISTANT_GENERATE_TEXT`.
Persisted queries: `voyagerContentcreationDashShares.3f82a2271a8c6a93dae7661d0e57ed26`, `voyagerIdentityDashInlineVerification.457eab64fc49e140e3f08096002af503`, `voyagerIdentityDashProfileBuilderSections.42ebe08c712be9c65be633393add7ac2`, `voyagerIdentityDashProfileEditFormPages.fb01e592800953eaa728cb21241a8323`, `voyagerIdentityDashProfileGoals.1c62ac608c59fecc62def9b204cfcb2b`, `voyagerIdentityDashProfileTopVoiceBadgeDetails.aafcc61c17c4dcf3efbb903ea000a426`, `voyagerNotificationsDashMultiSettingPrompt.37d8e9ad1af59746dc162d98d5530edb`, `voyagerOrganizationDashOrganizationAdministrators.387f55346526e4646d34f40be9ba67a9`, `voyagerOrganizationDashOrganizationMetrics.53ba7ef7b4d87f2499da681fd5078763`, `voyagerPremiumDashAnalyticsCard.55aaebed94218775b9b8c6b361d8932a`, `voyagerRelationshipsDashCustomInviteComposeView.f24aabf015c1d32204ca25f61b355877`, `voyagerSearchDashCoachMentionsCluster.641ea69b9d2663803d69d1d43d655c75`, `voyagerSearchDashReusableClusteredTypeahead.6e7335760075be6a9bdeaf5959967b37`, `voyagerSearchDashSharing.021133d38b88a4f99207a95d715275cb`.
Response fields: `deleteContentcreationDashShares`, `doBatchUpdateOrganizationRolesOrganizationDashOrganizationAdministrators`, `doSaveFormIdentityDashProfileEditFormPages`, `doValidateWorkEmailAddressIdentityDashInlineVerification`, `identityDashProfileBuilderSectionsByCurrentSection`, `identityDashProfileGoalsByViewee`, `identityDashProfileTopVoiceBadgeDetailsByViewee`, `notificationsDashMultiSettingPromptBySettingEntity`, `organizationDashOrganizationMetricsByOrganization`, `relationshipsDashCustomInviteComposeViewByInviter`, `searchDashCoachMentionsClusterByMentions`, `searchDashReusableClusteredTypeaheadByClustered`, `searchDashSharingByGroupMembers`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/WritingAssistantContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/repost/Repost;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerification;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/TopVoiceBadgeDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPageSaveResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/goals/GoalsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/goals/GoalsSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/profilebuilder/ProfileBuilderSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/DirectConnectCallAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/MultiSettingPrompt;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationAdministratorActorIdentityUnionForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationMetrics;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationRoleForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationRoleUpdateForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Role;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/RoleState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CustomInviteComposeView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/gai/CoachMentionsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/gai/CoachSearchEntityCluster;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadClusterViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/MultiStepFormPage;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="01d5f8e55ed7b7a8"></a>

## onNetworkResult

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesAnalyticsRepository$3;->onNetworkResult(Lcom/linkedin/android/architecture/data/Resource;)V
```


<a id="be1db0159d9520d3"></a>

## requestOrganizationAdminAccess

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/PagesDashRequestAdminAccessRepository;->requestOrganizationAdminAccess(Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Z)Landroidx/lifecycle/LiveData;
```


<a id="05f822ce100913de"></a>

## safeAddActorHeader

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesDataRequestUtils;->safeAddActorHeader(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```


<a id="111ad73404a4ea67"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/PagesFollowRepository$$ExternalSyntheticLambda1;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `pagedListComponent` | `register:v2` | Unknown |
| `featuredContentGroupTopic` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationFeaturedContentGroupTopic;->PRODUCT_HIGHLIGHTS Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationFeaturedContentGroupTopic;` | Unknown |
| `organizationalPageUrn` | `register:v10` | Unknown |
| `blockerEntity` | `toString(register:v10)` | Unknown |
| `invitationType` | `toDashGenericInvitationType(register:v10)` | Unknown |
| `membershipStatuses` | `register:v10` | Unknown |
| `includeJobState` | `field:Ljava/lang/Boolean;->TRUE Ljava/lang/Boolean;` | Unknown |
| `query` | `register:v10` | Unknown |
| `deepLinkUrl` | `register:v10` | Unknown |
| `resultFilter` | `register:v3` | Unknown |
| `companyUrn` | `register:v10` | Unknown |

Persisted queries: `voyagerFeedDashOrganizationalPageUpdates.e49a3ff9a21225486098b37f75e62ab5`, `voyagerGroupsDashGroupInsights.df0c5704a18baa6ff19ffdf353ee2ace`, `voyagerGroupsDashGroups.d8bb3b13d0fbf6ba4a663c29da58a3a9`, `voyagerGroupsDashGroups.f9947d514a15d572e8f9140575b1dc4c`, `voyagerIdentityDashProfileComponents.9463e430f904dd114fe856c8f23008ff`, `voyagerJobsDashJobsFeed.7feda7f00a84cd8427d4472e31723281`, `voyagerJobsDashSearchFilterClustersResource.4a3b04e4d980bf06ab986f66ef129f4e`, `voyagerJobsDashSearchFilterClustersResource.7460673af11d29572aab0b4d5fccf75e`, `voyagerJobsDashSkillAssessmentCards.11bc940098b8fc367955a188265ba07d`, `voyagerOrganizationDashOrgPageToEntityBlocks.12868ae36025a9d287bb0cc85c952029`, `voyagerOrganizationDashOrganizationalPageFollow.22b9e726f9c555b75a2c28a24f531c3b`, `voyagerRelationshipsDashSentInvitationViews.6f571b3dcee46f55815d0f993e0382d8`.
Response fields: `feedDashOrganizationalPageUpdatesByFeaturedContentsByPageAndTopic`, `groupsDashGroupInsightsByMemberHighlights`, `groupsDashGroupsByRelatedGroups`, `groupsDashGroupsByViewer`, `identityDashProfileComponentsByPagedListComponent`, `jobsDashJobsFeedByUpdatedModules`, `jobsDashSearchFilterClustersResourceByDeepLink`, `jobsDashSearchFilterClustersResourceByFilters`, `jobsDashSkillAssessmentCardsByMemberResult`, `organizationDashOrgPageToEntityBlocksByBlocker`, `organizationDashOrganizationalPageFollowByOrganization`, `relationshipsDashSentInvitationViewsByInvitationType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMemberHighlights;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Component;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/PagedComponentsCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobsFeedCardModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobsFeedMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SkillAssessmentCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SkillAssessmentCardsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrgPageToEntityBlock;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationFeaturedContentGroupTopic;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollowMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organizationfeed/OrganizationFeaturedContentMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/SentInvitationView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchFilterCluster;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="880729e5500417b3"></a>

## updatePageFollow

DEX: `classes5.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/pages/PagesFollowRepository;->updatePageFollow(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollow;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/FollowState;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/MutableLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollow$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollow;`. See the model inventory for field types.

<a id="a7508c035d25cf05"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesFragment$$ExternalSyntheticLambda7;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/messaging/suggestedrecipient/SuggestedRecipientViewData;`, `Lcom/linkedin/android/mynetwork/invitations/InviteePickerCardViewData;`, `Lcom/linkedin/android/mynetwork/invitations/InviteeSuggestionViewData;`, `Lcom/linkedin/android/mynetwork/invitations/premiumpages/InviteeAutoInviteSectionViewData;`, `Lcom/linkedin/android/pages/admin/PagesAdminRoleViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/ConversationCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/SuggestedRecipient;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPrompt;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/PromptActionUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/WantRateAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/voyager/messaging/RequestState;`, `Lproto/sdui/actions/core/PresentationStyle;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/130330`, `https://www.linkedin.com/help/linkedin/answer/a590020`, `https://www.linkedin.com/help/linkedin/answer/a595204`.

<a id="17485b8be2e1e09c"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesFragment$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/mypreferences/m/categories/communications`, `https://www.linkedin.com/help/linkedin/answer/119914`.

<a id="a0cd153c04571f13"></a>

## showErrorView$3

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesFragment;->showErrorView$3(Ljava/lang/Throwable;)V
```


<a id="5d855fd31862be17"></a>

## attachGraphQLPemTracking

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesPemTracker;->attachGraphQLPemTracking(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f5244d7b777d56a9"></a>

## attachPemTracking

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesPemTracker;->attachPemTracking(Lcom/linkedin/android/datamanager/DataRequest$Builder;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9b173057dc2b17d0"></a>

## trackErrorPage

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesPemTracker;->trackErrorPage(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/Throwable;)V
```


<a id="8be1454233a74a4e"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/PagesStaticUrlFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/ContentSeries;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="efacc0ec29865604"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesStaticUrlFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/PagesStaticUrlRepository;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PromoType$Builder;`. See the model inventory for field types.

<a id="1e7e17ab50a34385"></a>

## openInWebViewer

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/PagesUrlMappingImpl;->openInWebViewer(Ljava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `/company/setup/new/`, `https://www.linkedin.com`.

<a id="fae630e387238df5"></a>

## fetchOrganizationPeopleProfile

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/PeopleExplorerRepository;->fetchOrganizationPeopleProfile(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPeopleGroupingType;Lcom/linkedin/android/infra/paging/PagedConfig;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```


<a id="6fe61c97ba1f44f7"></a>

## isDataManagerExceptionWithSuccessStatusCode

DEX: `classes5.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/pages/ResourceUtils;->isDataManagerExceptionWithSuccessStatusCode(Lcom/linkedin/android/architecture/data/Resource;)Z
```


<a id="ffbd25b3bba332a1"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesAdminAssignRoleFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/pages/admin/PagesAdminOrganizationRoleRepository;Lcom/linkedin/android/pages/admin/PagesAdminAssignRoleTransformer;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `isPaidMediaRole` | `field:Ljava/lang/Boolean;->FALSE Ljava/lang/Boolean;` | Unknown |

Persisted queries: `voyagerOrganizationDashOrganizationRoleTypes.e7572f547c3b689a07ea989e802188e2`.
Response fields: `organizationDashOrganizationRoleTypesByFindPaidMediaRoles`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationRoleType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="8d5eb04d3b41d5fa"></a>

## attachViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesAdminAssignRoleFooterPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/125497`.

<a id="f0523c0287252aa2"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/PagesAdminFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="800811f2e06de9cb"></a>

## dashBatchUpdateOrganizationRoles

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/PagesAdminFeature;->dashBatchUpdateOrganizationRoles(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationRole;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationRole;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationRoleUpdate$Builder;`. See the model inventory for field types.

<a id="965ee078907b8dd4"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/admin/PagesAdminFeedShareStatusFeature$$ExternalSyntheticLambda0;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `SCREENING_QUESTION_TALENT_QUESTION`.
Model declarations: `Lcom/linkedin/android/pages/admin/PagesAdminFeedShareStatusFeature$$ExternalSyntheticLambda0;`. See the model inventory for field types.

<a id="8b124d6b3e279d26"></a>

## onRefresh

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/PagesAdminInviteConnectionsFeature$companyLiveData$1;->onRefresh()Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `companyURN` | `toString(register:v0)` | Unknown |
| `useCase` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviteeSuggestionsUseCase;->INVITEE_PICKER Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviteeSuggestionsUseCase;` | Unknown |
| `start` | `valueOf(0)` | Unknown |
| `count` | `valueOf(3)` | Unknown |

Persisted queries: `voyagerRelationshipsDashCommunityInviteeSuggestions.f51c8a3ea83d33c18e369f03637ce436`.
Response fields: `relationshipsDashCommunityInviteeSuggestionsByCommunity`.
Model declarations: `Lcom/linkedin/android/pages/admin/PagesAdminInviteConnectionsFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviteeSuggestion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviteeSuggestionsUseCase;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3af4ef640249d9f3"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesAdminNotificationsFeature$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```


<a id="daf859fa6a762227"></a>

## updateDashCardInCache

DEX: `classes5.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/pages/admin/PagesAdminNotificationsFeature;->updateDashCardInCache(Ljava/lang/String;Z)Landroidx/lifecycle/MutableLiveData;
```


<a id="b69b1b417a8d95c9"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/PagesAnalyticsDashFeature$createLastAdminUpdateLiveData$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/common/ClosedTimeRangeForInput$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/common/TimeRangeForInput$Builder;`. See the model inventory for field types.

<a id="b45f37cb58992cd8"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesAnalyticsDashFeature;-><init>(Lcom/linkedin/android/pages/PagesAnalyticsRepository;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/rumclient/RUMClient;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/pages/admin/PagesAnalyticsHighlightsDashTransformer;Lcom/linkedin/android/pages/admin/PagesAnalyticsPostCardTransformer;Lcom/linkedin/android/pages/admin/PagesAnalyticsCompetitorPostCardTransformer;Lcom/linkedin/android/pages/admin/PagesLeadAnalyticsHighlightsCardTransformer;Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/pages/admin/PagesPermissionUtils;)V
```


<a id="a88f8b3f1bdd5221"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesContentAnalyticsDashFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pages/admin/PagesContentAnalyticsDashFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnion$Builder;`. See the model inventory for field types.

<a id="bbd55304bef7d9f5"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesDashAdminRepository$fetchDashAdminNotificationCardsCount$graphQLLiveData$1;-><init>(Lcom/linkedin/android/pages/admin/PagesDashAdminRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="38e73c567e11a127"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesDashAdminRepository$fetchDashAdminNotificationCardsCount$graphQLLiveData$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pages/admin/PagesDashAdminRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="32ad6b7614a55a80"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/admin/PagesDashAdminRepository$fetchDashAdminNotificationCardsCount$graphQLLiveData$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `pendingAdminToken` | `field:Lcom/linkedin/android/pages/admin/PagesContentPemMetaData;->ORG_NOTIFICATIONS_MARK_READ Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;` | Unknown |

Persisted queries: `voyagerIdentityDashProfiles.b5f862ee6918ac8f993c02d1c125def5`.
Response fields: `identityDashProfilesByPendingAdminToken`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="ddbaf303f9ef191c"></a>

## fetchGraphQLNotificationCardsByOrganization

DEX: `classes5.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/pages/admin/PagesDashAdminRepository;->fetchGraphQLNotificationCardsByOrganization(Ljava/lang/String;Ljava/lang/String;[Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/paging/PagedConfig;)Landroidx/lifecycle/MediatorLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationNotificationType$Builder;`. See the model inventory for field types.

<a id="01af32b254abac01"></a>

## markDashAdminNotificationCardsCountAsRead

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/PagesDashAdminRepository;->markDashAdminNotificationCardsCountAsRead(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="b6b458dde77a8840"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesFollowerAnalyticsDashFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pages/admin/PagesFollowerAnalyticsDashFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnion$Builder;`. See the model inventory for field types.

<a id="af5a18adbe6caf7d"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/PagesFollowersHeaderPresenter$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteeReviewFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/98195`.

<a id="0d6648792c908139"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/PagesGuidedEditFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/mynetwork/curationHub/EntityListFeature$RemoveConnectionArguments;`, `Lcom/linkedin/android/mynetwork/discoveryDrawer/DiscoveryDrawerConfig;`, `Lcom/linkedin/android/notifications/pill/NotificationPillBottomSheetFeature$Argument;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollow;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/CohortReason$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntityType;`, `Lcom/linkedin/android/pegasus/merged/gen/common/TimeRangeForInput$Builder;`. See the model inventory for field types.

<a id="54644178e0882127"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/admin/activity/PagesAdminActivityFragment$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PageBadge$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PageBadge;`. See the model inventory for field types.

<a id="07a5628dafb983d3"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/activity/PagesAdminActivityFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pages/admin/activity/PagesAdminActivityFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationBadgingContext;`. See the model inventory for field types.

<a id="4d1dc7659000769d"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/analytics/PagesCompanyFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/pages/organization/CompanyRepository;Ljava/lang/String;Landroid/os/Bundle;)V
```


<a id="5540e4997f8abc20"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/analytics/PagesCompetitorAnalyticsFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnion$Builder;`, `Lcom/linkedin/android/premium/analytics/RequestContext;`. See the model inventory for field types.

<a id="ddfab7b13dc7f881"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/analytics/PagesNewsletterAnalyticsFeature;-><init>(Lcom/linkedin/android/pages/admin/PagesNewsletterRepository;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;)V
```


<a id="cd32cfa0d062bd4f"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/admin/analytics/PagesNewsletterAnalyticsFragment$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnion$Builder;`, `Lcom/linkedin/android/premium/analytics/RequestContext;`, `Lcom/linkedin/android/premium/analytics/view/AnalyticsViewData;`, `Lcom/linkedin/android/premium/analytics/view/FilterClusterViewData;`. See the model inventory for field types.

<a id="3ffdc40b8e6025d0"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/analytics/PagesSearchAppearancesAnalyticsFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnion$Builder;`. See the model inventory for field types.

<a id="0c39699fe90fdeb6"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/analytics/PagesVisitorAnalyticsFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnion$Builder;`, `Lcom/linkedin/android/premium/analytics/RequestContext;`. See the model inventory for field types.

<a id="3a7eaa69a3e47311"></a>

## advertisingGuidelines

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/campaignmanager/PagesCampaignManagerJSInterface;->advertisingGuidelines()V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/legal/ads-policy`.

<a id="8b6104364a8c2481"></a>

## linkedInAdsAgreement

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/campaignmanager/PagesCampaignManagerJSInterface;->linkedInAdsAgreement()V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/legal/sas-terms`.

<a id="00073e8235b0226c"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/companytab/PagesAdminDashboardRepository$dismissActionCard$graphQLLiveData$1;-><init>(Lcom/linkedin/android/pages/admin/companytab/PagesAdminDashboardRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="31ed5268426b4dda"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/admin/companytab/PagesAdminDashboardRepository$dismissActionCard$graphQLLiveData$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `managedEntity` | `build(register:v6)` | Unknown |
| `entity` | `build(register:v6)` | Unknown |

Persisted queries: `voyagerOrganizationDashSuggestedPageActionCards.8a1a04397c6209712c125589db3107c1`, `voyagerOrganizationDashSuggestedPageActionCards.e633c934968df799fa4b99b03b124917`.
Response fields: `organizationDashSuggestedPageActionCardsByManagedEntity`, `updateOrganizationDashSuggestedPageActionCards`.
Model declarations: `Lcom/linkedin/android/pages/admin/companytab/PagesAdminDashboardRepository$dismissActionCard$graphQLLiveData$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/SuggestedPageActionCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/SuggestedPageActionCardForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/SuggestedPageActionCardForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/SuggestedPageActionManagedEntityUnionForInput$Builder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="664f0c0ae8a5b95e"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/admin/competitor/PagesCompetitorAnalyticsEditPresenter$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TargetUrnUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="68462cb1bed1010c"></a>

## onBind

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/competitor/PagesCompetitorAnalyticsEditPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/pages/admin/competitor/PagesCompetitorAnalyticsEditItemViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a553615`.

<a id="766ad027deed47f6"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/edit/PagesAdminEditFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pages/inbox/PageMailboxUpdateRequest;`. See the model inventory for field types.

<a id="b33b2e2d96ee4994"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/edit/PagesAdminEditFragment$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```


<a id="c39dd1f34bab66ab"></a>

## onBind

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/edit/formfield/PagesToggleButtonFormFieldPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1356464`.

<a id="bd6286bd4ac9453b"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/factories/PagesAdminNotificationsFactory$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pages/admin/factories/PagesAdminNotificationsFactory$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/voyager/api/`.

<a id="a399243209d5de3c"></a>

## createGraphQLRequest$1

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/admin/feed/PagesAdminEmployeePostsFeature;->createGraphQLRequest$1(IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageUniqueIdentifierForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/feed/OrganizationalPageFeedUseCase;`. See the model inventory for field types.

<a id="046d385e77aee3f5"></a>

## createGraphQLRequest$2

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/admin/feed/PagesAdminFollowingFeedFeature;->createGraphQLRequest$2(IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageUniqueIdentifierForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/feed/OrganizationalPageFeedUseCase;`. See the model inventory for field types.

<a id="76e53bc78368e521"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/leadanalytics/PagesLeadAnalyticsFeature;-><init>(Lcom/linkedin/android/pages/admin/leadanalytics/PagesLeadAnalyticsCardTransformer;Lcom/linkedin/android/pages/admin/OrganizationLeadAnalyticsRepository;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;)V
```


<a id="1645063750ed0da3"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/admin/manageadmin/PagesManageIntegrationsFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pages/admin/manageadmin/PagesManageIntegrationsFeature;`. See the model inventory for field types.

<a id="de0abb475bd6f520"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/manageadmin/PagesManageIntegrationsFeature;-><init>(Landroid/os/Bundle;Lcom/linkedin/android/pages/admin/manageadmin/PagesUpdateIntegrationTransformer;Lcom/linkedin/android/pages/admin/manageadmin/PagesOrganizationAdministratorsTransformer;Lcom/linkedin/android/pages/admin/manageadmin/PagesManageIntegrationsRepository;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;)V
```


<a id="1fb5bbd04f484003"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/manageadmin/PagesManageIntegrationsPresenter$onBind$1$learnMoreClickableSpan$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a7434986`.

<a id="beebec040371d812"></a>

## onRefresh

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/managefollowing/PagesAdminFeedManageFollowingCardFeature$fetchCompany$1;->onRefresh()Landroidx/lifecycle/LiveData;
```


<a id="272ce225e873da61"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/managefollowing/tab/PagesRecommendationCardGroupFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/pages/member/render/PagesReusableCardGroupTransformer;Lcom/linkedin/android/pages/organization/OrganizationReusableCardFlowRepository;Lkotlin/coroutines/CoroutineContext;Lcom/linkedin/android/rumclient/RUMClient;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationUrn` | `toString(register:v9)` | Unknown |

Persisted queries: `voyagerOrganizationDashDiscoverCardGroups.5c0f325b83aa7c200ce010d9feb3fef7`.
Response fields: `organizationDashDiscoverCardGroupsByRecommended`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/templates/CardGroup;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="396bd418f9cb9872"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/admin/organizationfollower/PagesOrganizationFollowerHelperFeature;-><init>(Lcom/linkedin/android/datamanager/CacheRepository;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`. See the model inventory for field types.

<a id="c78b83a8c8d77230"></a>

## createGraphQLRequest$3

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/admin/pageposts/PagesAdminPublishedUpdatesFeature;->createGraphQLRequest$3(IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageUniqueIdentifierForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/feed/OrganizationalPageFeedUseCase;`. See the model inventory for field types.

<a id="7b191b5b46d7629d"></a>

## fetchDashOrganizationActors

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/shareActor/OrganizationActorRepository;->fetchDashOrganizationActors(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPermissionsForInput$Builder;`. See the model inventory for field types.

<a id="4fa380556e6385c8"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/admin/suggestions/PagesOrganizationSuggestionsFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organization` | `register:v8` | Unknown |
| `organizationSuggestionUrns` | `singletonList(register:v6)` | Unknown |

Persisted queries: `voyagerOrganizationDashSuggestions.719fb2d0659c1625123d96e7daa2e6c3`, `voyagerOrganizationDashSuggestions.7f8b60928d513a4ca856debcb7d91959`.
Response fields: `organizationDashSuggestionsByOrganization`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationSuggestion;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/Urn;`. See the model inventory for field types.

<a id="5accfb3bbd8f86d2"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/common/PagesOverflowUtils$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/messaging/messagelist/messagelistfooter/smartquickreplyitemviewdata/SmartQuickReplyItemViewData;`, `Lcom/linkedin/android/pages/admin/competitor/PagesCompetitorAnalyticsEditViewData;`, `Lcom/linkedin/android/pages/member/PagesMemberCustomBottomButtonViewData;`, `Lcom/linkedin/android/pages/member/home/PagesLeadGenFormEntryPointViewData;`, `Lcom/linkedin/android/pages/orgpage/components/gaiFeedback/PagesGAIFeedbackViewData;`, `Lcom/linkedin/android/pages/orgpage/components/premiumUpsell/PagesPremiumUpsellViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/ActionDataUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/PromoItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/CallToAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/CallToActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Competitor$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/navigation/OrganizationalPageMenuItemType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/pages/components/GAIFeedback;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumFunnelCommonHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/GPBPurchaseDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/PremiumPlanPriceDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;`, `Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationFeatureCardViewData;`, `Lcom/linkedin/android/premium/uam/chooser/ChooserDetailBottomCardViewData;`, `Lcom/linkedin/android/premium/uam/onepremium/LbpPricingInfo;`. See the model inventory for field types.

<a id="692e224195dd9736"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/common/PagesOverflowUtils$6;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/conversations/commentdetail/CommentDetailFragment;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/hiring/jobs/create?trk=flagship_tracker`.

<a id="11b54b0132e19e54"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/common/PagesOverflowUtils$9;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pages/admin/edit/formfield/PagesLocationViewData;`, `Lcom/linkedin/android/pages/admin/organizationfollower/PagesOrganizationFollowerViewData;`, `Lcom/linkedin/android/pages/common/PagesMergedPhoneActionViewData;`, `Lcom/linkedin/android/pages/common/PagesOrganizationCardItemListViewData;`, `Lcom/linkedin/android/pages/inbox/PagesConversationListAppBarViewData;`, `Lcom/linkedin/android/pages/inbox/PagesConversationListEmptyViewData;`, `Lcom/linkedin/android/pages/member/banner/PagesMemberBannerViewData;`, `Lcom/linkedin/android/pages/member/claim/PagesClaimConfirmFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/CallToAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/FollowState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/StockQuote;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/merged/gen/common/PhoneNumber;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.bing.com/search?q=`.

<a id="ac88bba6388009c4"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/company/CompanyDetailsFeature$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pages/admin/feed/PagesActorSelectionFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetVisibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="b65e23e7f945c823"></a>

## createGraphQLRequest$4

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/employeecontent/PagesEmployeeContentsSeeAllFeature;->createGraphQLRequest$4(IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```


<a id="e2d1b5c34304b7df"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerDashGeo.d261fb39d43bb07fd6faff4ddb5f4149`, `voyagerDashIndustries.ad76189b0faed1ba071972304276a343`, `voyagerEventsDashProfessionalEvents.740418900609a79f9218e3a843eb8b04`, `voyagerFeedDashOrganizationalPageAdminUpdates.2e2a29f5a3c3e4e1630888fae99c6b55`, `voyagerFeedDashOrganizationalPageAdminUpdates.92579966876f50879560a579f834cfce`, `voyagerFeedDashOrganizationalPageAdminUpdates.9f5cda76dffbc32a31825fd54dfeecf9`, `voyagerFeedDashOrganizationalPageUpdates.04904048d506402a9161bba5703d40d2`, `voyagerFeedDashOrganizationalPageUpdates.715954c3bd3002abc79e8708e3e07872`, `voyagerFeedDashOrganizationalPageUpdates.bcf33e9abb2f9dc08022368daf97c3db`, `voyagerFeedDashOrganizationalPageUpdates.def294ef4d8d43b7b53324bf739d00d3`, `voyagerFeedDashOrganizationalPageUpdates.e49a3ff9a21225486098b37f75e62ab5`, `voyagerFeedDashOrganizationalPageUpdates.fcfbcfea3cd19e909da038297dfae2c3`, `voyagerIdentityDashProfilePositions.e5cd3c0450224c5019714863c07fb27d`, `voyagerIdentityDashProfiles.b5f862ee6918ac8f993c02d1c125def5`, `voyagerIdentityDashProfiles.b72accdd6f31f264aff5dcf90de2535d`, `voyagerIdentityDashProfiles.f090b30e37159ec3207c6cddb0b675d3`, `voyagerJobsDashOrganizationWorkplacePolicies.a7381a48e819ba680e34542d2bd9b8aa`, `voyagerJobsTalentBrandDashOrganizationCommitments.e465857a3199c26bde4c920594390a08`, `voyagerMessagingDashMessengerMailboxCounts.d13b410ecb0fac47e2c3194061964156`, `voyagerOrganizationDashCompanies.2795b8923f52a9534d1d6d6b8454e1c6`, `voyagerOrganizationDashCompanies.58cc195bb6f3e7e73d6117d43245b6e9`, `voyagerOrganizationDashCompanies.6675f6fafb330eda065048dcef3b7320`, `voyagerOrganizationDashCompanies.7cf236d790d76f668f2cc5422e5e8e44`, `voyagerOrganizationDashCompanies.b2c9b85d2a6ac190afc97bd6474a0491`, `voyagerOrganizationDashCompanies.bbfd641f7fb8bbbbc7eff3fabf7fa08b`, `voyagerOrganizationDashDiscoverCardGroups.2b5cc9acd416cd3064955085c7edafb8`, `voyagerOrganizationDashDiscoverCardGroups.40da48a9854741e30153bfeccbf5460f`, `voyagerOrganizationDashDiscoverCardGroups.5c0f325b83aa7c200ce010d9feb3fef7`, `voyagerOrganizationDashEmployeeBroadcastHashtags.0d4041642e7652b56afe91b440d58cec`, `voyagerOrganizationDashEmployeeBroadcastHighlights.075c06a58e5b106d0b1ee7312a5d4981`, `voyagerOrganizationDashFollowers.205257cfbe73416a7ca847156f169d92`, `voyagerOrganizationDashFollowers.4d6f6dc2e0913e82503e3a4ec5f7758d`, `voyagerOrganizationDashFollowers.a4a25d1aa2815b3d939fd513414ca15c`, `voyagerOrganizationDashInformationCallout.884693fb43fcc03d9f1ec97a8b121fe6`, `voyagerOrganizationDashLeadAnalytics.a77cf317d588721877817a30ba05ba68`, `voyagerOrganizationDashLeadAnalytics.eab468b5fdeee65d884697c4d00f4d1c`, `voyagerOrganizationDashNotificationCards.65274c52b210b6b41f994a5ec7164e1e`, `voyagerOrganizationDashNotificationCounts.ac8587a582b5ee03864f00de7bf80845`, `voyagerOrganizationDashOnboardingItems.02acde300bae0195a1878de0853167b6`, `voyagerOrganizationDashOrgPageToEntityBlocks.12868ae36025a9d287bb0cc85c952029`, `voyagerOrganizationDashOrganizationAdministrators.387f55346526e4646d34f40be9ba67a9`, `voyagerOrganizationDashOrganizationAdministrators.743ac44d73fd630267bef25270d61b93`, `voyagerOrganizationDashOrganizationMetrics.3348dec0c1820c25789725ed6d00ed9a`, `voyagerOrganizationDashOrganizationPeopleGroupings.ecfa0f7788cd7c9e5ec96d991013827c`, `voyagerOrganizationDashOrganizationPostHighlightCards.2a4505daf395b86a1f10b0544022d1f9`, `voyagerOrganizationDashOrganizationRoleTypes.e7572f547c3b689a07ea989e802188e2`, `voyagerOrganizationDashOrganizationalPageAdminNavigation.87e91be039152b991f66b70a048469ce`, `voyagerOrganizationDashOrganizationalPageFollow.1e3d1091067bdce3672e661b56e40c42`, `voyagerOrganizationDashOrganizationalPageFollow.22b9e726f9c555b75a2c28a24f531c3b`, `voyagerOrganizationDashOrganizationalPageMenus.31567770777963b44473218857261c19`, `voyagerOrganizationDashOrganizationalPages.8f3ec16ce2a01ff05fd2e6fe7e688a1a`, `voyagerOrganizationDashOrganizationalPages.d8f85bcbb3759251055cc9ba82b3e9a6`, `voyagerOrganizationDashPageBadge.f98876f0daf131588c8d657be685d885`, `voyagerOrganizationDashPageMailbox.98c1ab5e4325446d6c2251a7c1499499`, `voyagerOrganizationDashPageMailbox.ac37bf42d0fa5658158fceec2b46be59`, `voyagerOrganizationDashPagesMessagingComposeViewContexts.9d4fa6e415f8f4df0fe46fef377ea548`, `voyagerOrganizationDashProductHelpfulPeople.0dada4c9d425e4463121e49bd118acc0`, `voyagerOrganizationDashProductHelpfulPeople.b1af91cfc992ba46d08c9f2a6f5fb566`, `voyagerOrganizationDashProductHelpfulPeople.c3e89cfc67ad48b818820ac34c35be8b`, `voyagerOrganizationDashProductIntegrations.89f7a8550dce6e894f5ad1604134f420`, `voyagerOrganizationDashProductIntegrations.cf1fb96a8b146a5b894afd8d2cb3a685`, `voyagerOrganizationDashProductUsageSurveys.8c409fa47661442c3fa2f5457dce4edf`, `voyagerOrganizationDashProductUsageSurveys.ac818b513b3ea888b81ffa08e83c2ed9`, `voyagerOrganizationDashProductUsageSurveys.c84045b672203c9f07ed926150cb4827`, `voyagerOrganizationDashProductUsageSurveys.df6b079477c4b784184741a004820435`, `voyagerOrganizationDashProducts.03ad04ed0fbb936cd682feeb1f139ad4`, `voyagerOrganizationDashProducts.4a72ef60f3c93ff63e75d675be992880`, `voyagerOrganizationDashProducts.84e433426a1b8da2e794077070ea47db`, `voyagerOrganizationDashProducts.e5cf1d78dcfc37323d5c3532be4c13bf`, `voyagerOrganizationDashSuggestedPageActionCards.8a1a04397c6209712c125589db3107c1`, `voyagerOrganizationDashSuggestedPageActionCards.e633c934968df799fa4b99b03b124917`, `voyagerOrganizationDashSuggestions.719fb2d0659c1625123d96e7daa2e6c3`, `voyagerOrganizationDashSuggestions.7f8b60928d513a4ca856debcb7d91959`, `voyagerOrganizationDashViewWrapper.4b15097539e1d556edb239f22043b85b`, `voyagerOrganizationDashWorkplaceHighlights.eedac0b4a01ada7fb42b3554edad6d16`, `voyagerRelationshipsDashCommunityInviteeSuggestions.f51c8a3ea83d33c18e369f03637ce436`, `voyagerSearchDashReusableTypeahead.3860e6ddb74e55616eff37780ce62b7d`, `voyagerSearchDashReusableTypeahead.8799bd799ed9255e26986489798c0c60`.

<a id="4c890d60019f3f2c"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;-><init>()V
```


<a id="dceba74549dd4e6d"></a>

## adminCompany

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->adminCompany(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPermissionsForInput;Ljava/lang/Integer;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `viewerPermissions` | `parameter:arg0` | Unknown |
| `count` | `register:v4` | Unknown |
| `start` | `register:v5` | Unknown |

Persisted queries: `voyagerOrganizationDashCompanies.37fb279ceee4faf3fb1134b344d884e7`.
Response fields: `organizationDashCompaniesByViewerPermissions`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="9cd9efabe677a5d2"></a>

## adminOrganizationalPage

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->adminOrganizationalPage(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPagePermissionsForInput;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `orgPageViewerPermissions` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerOrganizationDashOrganizationalPages.8f3ec16ce2a01ff05fd2e6fe7e688a1a`.
Response fields: `organizationDashOrganizationalPagesByViewerPermissions`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPage;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c4ca931bfd92cc78"></a>

## companiesByUsingProduct

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->companiesByUsingProduct(Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `productUrn` | `parameter:arg2` | Unknown |
| `start` | `register:v3` | Unknown |
| `count` | `register:v4` | Unknown |

Persisted queries: `voyagerOrganizationDashCompanies.6675f6fafb330eda065048dcef3b7320`.
Response fields: `organizationDashCompaniesByUsingProduct`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="d979ef5a41df58bf"></a>

## organizationAdminUpdatesByTimeRange

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->organizationAdminUpdatesByTimeRange(Ljava/lang/String;Lcom/linkedin/android/pegasus/merged/gen/common/TimeRangeForInput;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationalPageUrn` | `parameter:arg0` | Unknown |
| `timeRange` | `parameter:arg1` | Unknown |
| `count` | `parameter:arg2` | Unknown |

Persisted queries: `voyagerFeedDashOrganizationalPageAdminUpdates.9f5cda76dffbc32a31825fd54dfeecf9`.
Response fields: `feedDashOrganizationalPageAdminUpdatesByAdminFeedByTimeRange`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organizationfeed/update/OrganizationalPageAdminUpdate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="af6a33b11cfc4d6c"></a>

## organizationCompaniesByUniversalName

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->organizationCompaniesByUniversalName(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `universalName` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerOrganizationDashCompanies.976f24db278a8cdca745a9ffa432cd5f`.
Response fields: `organizationDashCompaniesByUniversalName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="2087e344ed085a82"></a>

## organizationEventList

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->organizationEventList(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventTimeBasedFilter;Ljava/lang/Integer;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organization` | `parameter:arg0` | Unknown |
| `timeBasedFilter` | `register:v4` | Unknown |
| `entryCriteria` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventEntryCriteria;->PUBLIC Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventEntryCriteria;` | Unknown |
| `start` | `register:v5` | Unknown |
| `count` | `register:v6` | Unknown |

Persisted queries: `voyagerEventsDashProfessionalEvents.740418900609a79f9218e3a843eb8b04`.
Response fields: `eventsDashProfessionalEventsByOrganization`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventEntryCriteria;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3ca6ea677585bf2e"></a>

## organizationFullCompaniesById

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->organizationFullCompaniesById(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `companyUrn` | `register:v6` | Unknown |
| `skipStockQuote` | `register:v0` | Unknown |

Persisted queries: `voyagerOrganizationDashCompanies.a4c0f4a3a312e755a143f51001c950ab`, `voyagerOrganizationDashCompanies.aa595b0dc0999ef16ec56c32638091b3`, `voyagerOrganizationDashCompanies.c5edef435b8cd53a589a822a02bf0be6`.
Response fields: `organizationDashCompaniesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`. See the model inventory for field types.

<a id="aa239593891c3dfb"></a>

## organizationNotificationCountsByOrganization

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->organizationNotificationCountsByOrganization(Ljava/lang/Boolean;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organization` | `parameter:arg1` | Unknown |
| `updateLastVisit` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerOrganizationDashNotificationCounts.ac8587a582b5ee03864f00de7bf80845`.
Response fields: `organizationDashNotificationCountsByOrganization`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/notifications/NotificationCounts;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="eed2424aaf6bdf6e"></a>

## organizationSearchMultiTypesTypeahead

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->organizationSearchMultiTypesTypeahead(Ljava/lang/String;Ljava/util/ArrayList;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `keywords` | `parameter:arg0` | Unknown |
| `types` | `parameter:arg1` | Unknown |

Persisted queries: `voyagerSearchDashReusableTypeahead.3860e6ddb74e55616eff37780ce62b7d`.
Response fields: `searchDashReusableTypeaheadByMultiTypes`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="83bec5608dc4aafa"></a>

## organizationalPageMemberPosts

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->organizationalPageMemberPosts(Ljava/lang/String;Ljava/lang/Integer;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organizationfeed/OrganizationalPageFeedFilterType;Ljava/lang/String;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationalPageUrn` | `parameter:arg0` | Unknown |
| `count` | `register:v4` | Unknown |
| `filter` | `register:v5` | Unknown |
| `moduleKey` | `ORGANIZATION_MEMBER_FEED_PHONE` | Unknown |
| `paginationToken` | `register:v6` | Unknown |
| `start` | `register:v7` | Unknown |

Persisted queries: `voyagerFeedDashOrganizationalPageUpdates.def294ef4d8d43b7b53324bf739d00d3`.
Response fields: `feedDashOrganizationalPageUpdatesByOrganizationalPageFeed`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="60ef42917fdf3b82"></a>

## organizationalPageUpdatesByEmployeeContentFeed

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->organizationalPageUpdatesByEmployeeContentFeed(Ljava/lang/String;Ljava/lang/Integer;Ljava/util/List;Ljava/lang/Boolean;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `vanityNameOrId` | `parameter:arg0` | Unknown |
| `organizationalPageType` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/entities/shared/OrganizationalPageType;->COMPANY Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/entities/shared/OrganizationalPageType;` | Unknown |
| `count` | `register:v4` | Unknown |
| `feedType` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FeedType;->ORGANIZATION_EMPLOYEES_POSTS Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FeedType;` | Unknown |
| `highlightedUpdateUrns` | `register:v5` | Unknown |
| `isCarouselTeaser` | `register:v6` | Unknown |
| `moduleKey` | `register:v7` | Unknown |
| `paginationToken` | `register:v8` | Unknown |
| `start` | `register:v9` | Unknown |

Persisted queries: `voyagerFeedDashOrganizationalPageUpdates.bcf33e9abb2f9dc08022368daf97c3db`.
Response fields: `feedDashOrganizationalPageUpdatesByEmployeeContentFeed`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/entities/shared/OrganizationalPageType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FeedType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="eff5eae8986007f0"></a>

## updatesByAdminUseCase

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;->updatesByAdminUseCase(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/feed/OrganizationalPageFeedUseCase;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageUniqueIdentifierForInput;Ljava/lang/Integer;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationalPageFeedUseCase` | `parameter:arg0` | Unknown |
| `organizationalPageIdOrUniversalName` | `parameter:arg1` | Unknown |
| `count` | `parameter:arg2` | Unknown |
| `organizationalPageFeedUseCaseFilter` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/feed/OrganizationalPageFeedUseCaseFilter;->ALL Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/feed/OrganizationalPageFeedUseCaseFilter;` | Unknown |
| `paginationToken` | `register:v6` | Unknown |
| `pinnedUpdateUrn` | `register:v7` | Unknown |
| `start` | `register:v8` | Unknown |

Persisted queries: `voyagerFeedDashOrganizationalPageAdminUpdates.2e2a29f5a3c3e4e1630888fae99c6b55`.
Response fields: `feedDashOrganizationalPageAdminUpdatesByUpdatesByAdminUseCase`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/feed/OrganizationalPageFeedUseCaseFilter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organizationfeed/update/OrganizationalPageAdminUpdate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3b4157ef48a34191"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/inbox/PageMailboxRepository$fetchPageMailboxesForPreload$1$1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="829d1713cf8b7801"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxConversationListFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/pages/inbox/PagesInboxRepository;Ljavax/inject/Provider;Lcom/linkedin/android/pages/inbox/PagesInboxConversationListAppBarTransformer;Lcom/linkedin/android/pages/inbox/PagesInboxEmptyStateTransformer;Landroid/os/Bundle;)V
```


<a id="791ec4ee6372e3aa"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxConversationStarterFeature$createComposePageLiveData$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="145a9aa2db6ec0fa"></a>

## updateComposePageViewDataV2$default

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxConversationStarterFeature;->updateComposePageViewDataV2$default(Lcom/linkedin/android/pages/inbox/PagesInboxConversationStarterFeature;Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/architecture/data/Resource;I)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/Conversation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeNavigationContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeOptionType;`. See the model inventory for field types.

<a id="60152ad539971940"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxRepository$fetchPageInboxByUrn$graphQLLiveData$1;-><init>(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pages/inbox/PagesInboxRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="cf14c4d0b8c8b6d2"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxRepository$fetchPageInboxByUrn$graphQLLiveData$1;-><init>(Lcom/linkedin/android/pages/inbox/PagesInboxRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="537b7be2652404e8"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxRepository$fetchPageInboxByUrn$graphQLLiveData$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerMessagingDashMessengerMailboxCounts.d13b410ecb0fac47e2c3194061964156`, `voyagerOrganizationDashPageMailbox.c37d6e062ed33b8df3796c2e05cec924`, `voyagerOrganizationDashPagesMessagingComposeViewContexts.9d4fa6e415f8f4df0fe46fef377ea548`.
Response fields: `messengerMailboxCountsByMailbox`, `organizationDashPageMailboxById`, `organizationDashPagesMessagingComposeViewContextsByPageRecipient`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PageMailbox;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/messaging/PagesMessagingComposeViewContext;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/MailboxCount;`. See the model inventory for field types.

<a id="0a5da3b8625b5a31"></a>

## fetchPageInboxByUrn

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxRepository;->fetchPageInboxByUrn(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="2d795c12445db9dc"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxSettingsFeature$createSettingsForInboxLiveData$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pages/inbox/PageMailboxUpdateRequest;`. See the model inventory for field types.

<a id="79c17d5d8291fb87"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/inbox/PagesInboxSettingsFragment$$ExternalSyntheticLambda3;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a7474393`.

<a id="258737105b85f155"></a>

## inflateContainer

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/inbox/PagesRestrictedMemberManagementHelpBottomSheet;->inflateContainer(Landroid/view/View;Landroid/view/LayoutInflater;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1513678`.

<a id="d0977391b3166034"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/inbox/conversationsearch/PagesMessagingSearchFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/messaging/repo/sdk/VoyagerMailboxConfigProvider;Lcom/linkedin/android/pages/inbox/PagesInboxRepository;Lcom/linkedin/android/pages/inbox/conversationsearch/PagesMessagingSearchFilterPillListTransformer;)V
```

Model declarations: `Lcom/linkedin/android/messenger/data/model/MailboxConfig;`. See the model inventory for field types.

<a id="17776064afdb8f4b"></a>

## updateEdgeSetting

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/member/PagesEdgeSettingRepository;->updateEdgeSetting(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`. See the model inventory for field types.

<a id="d556c51d6860a2a1"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/PagesHomeNewsletterFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/PagesContentSeriesRepository;Lcom/linkedin/android/pages/member/home/PagesHomeNewsletterTransformer;)V
```


<a id="ae93c2b90ac202c0"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/member/PagesLocationsFeature$1$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pages/member/home/PagesLeadGenFormEntryPointViewData;`, `Lcom/linkedin/android/pages/member/requestadminaccess/PagesRequestAdminAccessFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PageBadge;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/templates/CardGroup;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="73948ee3605c1950"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/PagesMemberAboutDetailFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/pages/member/about/PagesAboutTabTransformer;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/rumclient/RUMClient;)V
```


<a id="d9f105682dec8f27"></a>

## createGraphQLRequest$5

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/member/PagesMemberPostsFeature;->createGraphQLRequest$5(IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organizationfeed/OrganizationalPageFeedFilterType;`. See the model inventory for field types.

<a id="6d8e6eb66b41bbdb"></a>

## safeModelUpdated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/PagesMemberViewModel$1;->safeModelUpdated(Lcom/linkedin/data/lite/DataTemplate;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/reaction/SocialActivityCountsReactionRequester;`, `Lcom/linkedin/android/groups/dash/entity/carousel/GroupsCarouselItemComponentViewData;`, `Lcom/linkedin/android/groups/dash/entity/list/GroupsListItemViewData;`, `Lcom/linkedin/android/groups/info/GroupsCourseRecommendationsFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/InterestEntity$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionTypeCount;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourse$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/recommendations/RecommendationContent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/recommendations/RecommendationContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/recommendations/RecommendationContentUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/recommendations/RecommendationContentUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/follow/FollowRecommendationEntity$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/EntityAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/EntityAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/EntityActionDetails$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/EntityActionDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/InnerEntities;`, `Lcom/linkedin/android/pegasus/gen/voyager/feed/render/SaveAction;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity$Builder;`. See the model inventory for field types.

<a id="b4b0eb56c3c0af60"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/PagesPrivacyCountBottomSheetFragment$onViewCreated$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6289118`.

<a id="99f379c3e6252676"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/member/PagesViewAllPagesFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/companyinsights/CompanyInsightsType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata$Builder;`. See the model inventory for field types.

<a id="20b7794c62a4ed25"></a>

## inflateContainer

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/PagesViewerOptBottomSheetFragment;->inflateContainer(Landroid/view/View;Landroid/view/LayoutInflater;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetVisibility;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6235456`.

<a id="5028f4d72a959789"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/PagesViewerOptLegoFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/pages/member/PagesViewerOptRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pages/member/PagesViewerOptLegoTransformer;)V
```


<a id="658c602b1403d4e1"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/about/PagesDashOverviewCardTransformer$formatLearnMoreSpan$1;-><init>(Landroid/view/ContextThemeWrapper;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6275638`.

<a id="35e2dca5dd8244e9"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/about/PagesMemberAboutCommitmentsFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/organization/OrganizationCommitmentsRepository;Lcom/linkedin/android/pages/member/about/PagesAboutCommitmentsCardTransformer;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/rumclient/RUMClient;)V
```


<a id="34723784d77fa2e1"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/about/PagesMemberAboutCommitmentsInfoBottomSheetFragment;-><init>(Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/infra/webviewer/WebRouterUtil;Lcom/linkedin/android/litrackinglib/metric/Tracker;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a772302`.

<a id="316c42acf7dccf4c"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/member/about/PagesMemberAboutCompanyFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="b331a90f960e6a19"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/about/PagesMemberAboutWorkplacePolicyFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/organization/WorkplacePolicyRepository;Lcom/linkedin/android/pages/member/about/PagesAboutWorkplacePolicyTransformer;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/rumclient/RUMClient;)V
```


<a id="c76968d31edd7505"></a>

## onMenuPopupClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/about/crunchbase/PagesDashCrunchbaseMenuPopupOnClickListener;->onMenuPopupClick(Landroid/view/View;Ljava/lang/Object;Lcom/linkedin/android/infra/ui/popupmenu/MenuPopupActionModel;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/96489`.

<a id="f29829d7486bdf67"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/claim/PagesClaimSectionPresenter$3;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pages/member/claim/PagesClaimSectionPresenter$3;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`. See the model inventory for field types.

<a id="2b7d5bcd0467b130"></a>

## fetchOrganizationalPageFeedDash

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/member/contextuallanding/PagesOrganizationFeedUpdateFeatureImpl;->fetchOrganizationalPageFeedDash(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="32d6d1b35e989d91"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/employee/PagesMemberEmployeeBroadcastsFeature;-><init>(Lkotlin/coroutines/CoroutineContext;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/organization/OrganizationUpdatesV2Repository;Lcom/linkedin/android/pages/member/employee/PagesEmployeeBroadcastCarouselTransformer;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationalPageUrn` | `toString(register:v10)` | Unknown |

Persisted queries: `voyagerFeedDashOrganizationalPageUpdates.fcfbcfea3cd19e909da038297dfae2c3`.
Response fields: `feedDashOrganizationalPageUpdatesByEmployeeBroadcastsCarousel`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="f42ff3f5a6770db2"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/employee/PagesMemberEmployeeHomeInformFeature;-><init>(Lkotlin/coroutines/CoroutineContext;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/rumclient/RUMClient;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/pages/member/employee/PagesDashMemberEmployeeHomeInformCarouselTransformer;Lcom/linkedin/android/pages/organization/OrganizationEmployeesFlowRepository;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `company` | `register:v12` | Unknown |

Persisted queries: `voyagerOrganizationDashWorkplaceHighlights.eedac0b4a01ada7fb42b3554edad6d16`.
Response fields: `organizationDashWorkplaceHighlightsByCompany`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/WorkplaceHighlight;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="1438531c353326d0"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/employee/PagesMemberTrendingEmployeeContentFeature;-><init>(Lkotlin/coroutines/CoroutineContext;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/organization/OrganizationUpdatesV2Repository;Lcom/linkedin/android/pages/member/employee/PagesEmployeeBroadcastCarouselTransformer;)V
```


<a id="e9766aac98820259"></a>

## getDetourPreview

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/member/employee/detour/BroadcastToShareDetourManager;->getDetourPreview(Lorg/json/JSONObject;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="ea3d16e8daad051f"></a>

## setUp$2

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/PagesMemberProductsFeature;->setUp$2()V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProductState;`. See the model inventory for field types.

<a id="0fb2b45c76007e9a"></a>

## onRefresh

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/PagesMemberSingleProductFeature$fetchDashCompany$1;->onRefresh()Landroidx/lifecycle/LiveData;
```


<a id="45d5b15998c61f27"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/PagesProductTopCardDashPresenter$createProductCategoryClickableSpan$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/products`.

<a id="32fd486b7d81c36f"></a>

## attachViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/PagesProductTopCardDashPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/124829`.

<a id="284e1d584b4b2607"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/PagesProductYoutubePlayerPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```


<a id="912c8ae12e75c7c8"></a>

## setUp

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/ProductAboutSectionDashFeature;->setUp(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="5ab5d848cf6b1af3"></a>

## createMicroSurveyInfoBottomSheetBundle

DEX: `classes5.dex`. Return: `android.os.Bundle`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/ProductAboutSectionDashTransformer;->createMicroSurveyInfoBottomSheetBundle()Landroid/os/Bundle;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a516759`.

<a id="804328c08ab433cd"></a>

## transform

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/ProductHelpfulPeopleSectionTransformer;->transform(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1489337`.

<a id="86f817a54b0b553e"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/TrendingProductsSurveyFragment$setUpForms$2;->onClick(Landroid/view/View;)V
```


<a id="270aa6b74aef2426"></a>

## navigateToArticle

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/TrendingProductsSurveyFragment;->navigateToArticle()V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/`.

<a id="44d6e1d54fa314d4"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/TrendingProductsSurveyFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1489337`.

<a id="dddfd0fb7d9ce276"></a>

## submitProductSkillDash

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/addskill/OrganizationProductAddSkillManager;->submitProductSkillDash(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Skill$Builder;`. See the model inventory for field types.

<a id="4c29aa09286dde42"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/recommendation/ProductRecommendationIntroViewData;-><init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/lms/answer/119839`.

<a id="7b45293cdc354a0a"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/recommendation/ProductRecommendationReviewFormPresenter$onBind$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pages/member/productsmarketplace/recommendation/ProductRecommendationReviewViewData;`, `Lcom/linkedin/android/pages/member/productsmarketplace/recommendations/ProductRecommendationFormFeature;`. See the model inventory for field types.

<a id="c9c17495a08c6d23"></a>

## deleteRecommendation

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/recommendations/ProductRecommendationInteractionFeature;->deleteRecommendation(Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Central routes: `MARKETPLACES_MARKETPLACE_REVIEWS`.

<a id="f37c6304e3e6f176"></a>

## setUp

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/productsmarketplace/recommendations/ProductRecommendationsSectionDashFeature;->setUp(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`. See the model inventory for field types.

<a id="a4e83b704d332b5f"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/render/PagesReusableCardCtaPresenter$$ExternalSyntheticLambda1;->onClick(Landroid/view/View;)V
```

Central routes: `MARKETPLACES_SERVICE_QUESTIONNAIRE`.
Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalQuestionnaireFormViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingType;`. See the model inventory for field types.

<a id="43628e1007f61f64"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/member/requestadminaccess/PagesRequestAdminAccessFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/pages/PagesDashRequestAdminAccessRepository;Lcom/linkedin/consistency/ConsistencyManager;Lcom/linkedin/android/pages/member/requestadminaccess/PagesDashRequestAdminAccessTransformer;Lcom/linkedin/android/infra/savedstate/SavedState;)V
```


<a id="54636ab74951af24"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl$1;-><init>(Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;ILcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Persisted queries: `voyagerDashGeo.d261fb39d43bb07fd6faff4ddb5f4149`, `voyagerDashIndustries.ad76189b0faed1ba071972304276a343`.
Response fields: `dashGeoByAllCountries`, `dashIndustriesAll`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Industry;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3f5643fab53d2a2a"></a>

## getAggregateRequestBuilder

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl$1;->getAggregateRequestBuilder()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```

Central routes: `MUX`.

<a id="ad2d7bf57b6e9043"></a>

## parseAggregateResponse

DEX: `classes5.dex`. Return: `com.linkedin.android.infra.AggregateResponse`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl$1;->parseAggregateResponse(Ljava/util/Map;)Lcom/linkedin/android/infra/AggregateResponse;
```


<a id="96b036d166fef28f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl$3;-><init>(Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="12dec602c18fa919"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl$3;-><init>(Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="e9a3ddeff17e3707"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl$3;-><init>(Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="826fb26fd462ab2a"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `skipStockQuote` | `register:v4` | Unknown |
| `OrganizationPermissionCheckByUniversalName` | `companyIdToDashUrn(register:v8)` | Unknown |
| `organizationProductUrn` | `register:v8` | Unknown |

Persisted queries: `voyagerOrganizationDashCompanies.03060bbfd12e3c64fd08e6870bb83b07`, `voyagerOrganizationDashCompanies.10d564f5f29a55c507908e931fc0fe4e`, `voyagerOrganizationDashCompanies.33fb4318d98a2d8549b6fe6dabf3684a`, `voyagerOrganizationDashCompanies.3e2209e1214aaf1520cfecc6b80aeddd`, `voyagerOrganizationDashCompanies.4cf2c553b497d8e809a8c168aacefb9f`, `voyagerOrganizationDashCompanies.e149d9186bcab95483b6fc09aebfcac2`, `voyagerOrganizationDashProducts.05c6c4aff69b9c723c3ec8070cdd8fca`.
Response fields: `organizationDashProductsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="75ba920c1b2d6ec8"></a>

## fetchCompanyAdminEditAggregateResponseById

DEX: `classes5.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;->fetchCompanyAdminEditAggregateResponseById(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;ZI)Landroidx/lifecycle/MediatorLiveData;
```


<a id="f87a1abaf8da91f1"></a>

## fetchDashCompany

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;->fetchDashCompany(Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="116d830e9d599d00"></a>

## fetchDashCompanyById

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;->fetchDashCompanyById(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="f04b17731ff093af"></a>

## fetchDashCompanyByIdWithRumSessionId

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;->fetchDashCompanyByIdWithRumSessionId(Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="37da98d77efe649e"></a>

## build

DEX: `classes5.dex`. Return: `com.linkedin.android.pages.organization.CompanyRequest`.

```text
Lcom/linkedin/android/pages/organization/CompanyRequest$Builder;->build()Lcom/linkedin/android/pages/organization/CompanyRequest;
```


<a id="6dfd44d66b5a220c"></a>

## fetchOrganizationEvents

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/organization/OrganizationEventRepo;->fetchOrganizationEvents(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventTimeBasedFilter;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```


<a id="36f39336e7c75a59"></a>

## fetchPagedOrganizationEvents

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/organization/OrganizationEventRepo;->fetchPagedOrganizationEvents(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventTimeBasedFilter;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```


<a id="ff604287c19f6bb6"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/organization/OrganizationFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="7261ae7c070acbdd"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/organization/OrganizationLocationRepository$1;-><init>(Lcom/linkedin/android/pages/organization/OrganizationLocationRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;I)V
```


<a id="6c4dd06f342f7cdf"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/organization/OrganizationLocationRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `universalName` | `register:v1` | Unknown |
| `companyUrn` | `companyIdToDashUrn(field:Lcom/linkedin/restli/common/EmptyRecord;->BUILDER Lcom/linkedin/restli/common/EmptyRecordBuilder;)` | Unknown |

Persisted queries: `voyagerOrganizationDashCompanies.84e64c2fcc82449744a4421788777398`, `voyagerOrganizationDashCompanies.e9ac5ff28d0c15783e64e77874a7dfce`.
Response fields: `organizationDashCompaniesById`, `organizationDashCompaniesByUniversalName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="149e8a0583372278"></a>

## fetchReusableCardGroup

DEX: `classes5.dex`. Return: `kotlinx.coroutines.flow.Flow`.

```text
Lcom/linkedin/android/pages/organization/OrganizationReusableCardFlowRepository;->fetchReusableCardGroup(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Lkotlinx/coroutines/flow/Flow;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `memberTabType` | `build(field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MemberTabType$Builder;->INSTANCE Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MemberTabType$Builder;,parameter:arg2)` | Unknown |
| `organization` | `parameter:arg1` | Unknown |

Persisted queries: `voyagerOrganizationDashDiscoverCardGroups.2b5cc9acd416cd3064955085c7edafb8`.
Response fields: `organizationDashDiscoverCardGroupsByOrganization`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MemberTabType$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/templates/CardGroup;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="f3db911d8f456441"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/orgpage/components/gaiFeedback/PagesGAIFeedbackFormPresenter$getClickableSpanned$1;-><init>(Lcom/linkedin/android/pages/orgpage/components/gaiFeedback/PagesGAIFeedbackFormPresenter;Lcom/linkedin/android/litrackinglib/metric/Tracker;[Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a5943259`.

<a id="d133e0985735dd2d"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/orgpage/components/gaiFeedback/PagesGAIFeedbackFormPresenter$getClickableSpanned$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a5943259`.

<a id="f00c2e9d4662eb1e"></a>

## apply

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pages/orgpage/components/targetedContentWrapper/PagesTargetedContentWrapperTransformer;->apply(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pages/orgpage/components/targetedContentWrapper/PagesTargetedContentWrapperTransformer$TargetedContentInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ImageUrl;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttributeData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/pages/components/TargetedContentWrapper;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/Media;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/MediaSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/TargetedContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/Video;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://img.youtube.com/vi/%s/hqdefault.jpg`.

<a id="a10646d940a3d1a4"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/orgpage/menu/PagesUnlockInvitesBottomSheetFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/pages/organization/CompanyRepositoryImpl;)V
```


<a id="4d4ff10e8afc4de1"></a>

## fetchView

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/orgpage/viewwrapper/PagesViewWrapperRepository;->fetchView(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/pages/ViewContext;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;ILcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsFilterQueryForInput;)Landroidx/lifecycle/LiveData;
```


<a id="8475af431a2d3edc"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository$$ExternalSyntheticLambda1;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `productURN` | `register:v6` | Unknown |
| `productURN` | `register:v6` | Unknown |
| `organizationUrn` | `m(field:Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;->pagesGraphQLClient Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;,voyagerOrganizationDashProducts.4a72ef60f3c93ff63e75d675be992880,OrganizationProductsBySimilarProducts)` | Unknown |
| `organizationVanityName` | `m(field:Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;->pagesGraphQLClient Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;,voyagerOrganizationDashProducts.4a72ef60f3c93ff63e75d675be992880,OrganizationProductsBySimilarProducts)` | Unknown |

Persisted queries: `voyagerOrganizationDashFollowers.4d6f6dc2e0913e82503e3a4ec5f7758d`, `voyagerOrganizationDashProductHelpfulPeople.0dada4c9d425e4463121e49bd118acc0`, `voyagerOrganizationDashProductHelpfulPeople.b1af91cfc992ba46d08c9f2a6f5fb566`, `voyagerOrganizationDashProductHelpfulPeople.c3e89cfc67ad48b818820ac34c35be8b`, `voyagerOrganizationDashProductIntegrations.89f7a8550dce6e894f5ad1604134f420`, `voyagerOrganizationDashProductIntegrations.cf1fb96a8b146a5b894afd8d2cb3a685`, `voyagerOrganizationDashProducts.4a72ef60f3c93ff63e75d675be992880`.
Response fields: `organizationDashFollowersByRelevantFollowersForViewerAndOrganization`, `organizationDashProductHelpfulPeopleByOrganizationVanityName`, `organizationDashProductHelpfulPeopleByProduct`, `organizationDashProductHelpfulPeopleByVanityName`, `organizationDashProductIntegrationsByProduct`, `organizationDashProductIntegrationsByVanityName`, `organizationDashProductsBySimilarProducts`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/FollowersMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationFollower;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/ProductHelpfulPerson;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/ProductIntegration;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="1f2d644daca44d36"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository$fetchCompanyByProductUrn$1;-><init>(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="a2af98897bb297cc"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository$fetchCompanyByProductUrn$1;-><init>(Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3c518b39a3eb0156"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository$fetchCompanyByProductUrn$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="2b3a1a0f6a010e33"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository$fetchCompanyByProductUrn$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationProductUrn` | `register:v9` | Unknown |
| `universalName` | `register:v9` | Unknown |

Persisted queries: `voyagerOrganizationDashProducts.03ad04ed0fbb936cd682feeb1f139ad4`, `voyagerOrganizationDashProducts.e5cf1d78dcfc37323d5c3532be4c13bf`.
Response fields: `organizationDashProductsById`, `organizationDashProductsByUniversalName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="29a222c31dffd17e"></a>

## fetchProductByUrn$default

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;->fetchProductByUrn$default(Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="5b9156e6c1a9eab2"></a>

## saveProductUserResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/productmarketplace/OrganizationProductDashRepository;->saveProductUserResponse(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Z)V
```


<a id="2823b9ab8d7e440a"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/productmarketplace/ProductRecommendationRepository$deleteReviewCard$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pages/productmarketplace/ProductRecommendationRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="a03123937b050511"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/productmarketplace/ProductRecommendationRepository$deleteReviewCard$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/productmarketplace/ProductRecommendationRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="32a6c4b7e9d6b72d"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/productmarketplace/ProductRecommendationRepository$deleteReviewCard$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `productUrn` | `register:v2` | Unknown |

Persisted queries: `voyagerMarketplacesDashProductReviewForm.a50bb8c807f55aa3282c3a3a2aaea18c`.
Response fields: `marketplacesDashProductReviewFormByProduct`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationFormMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="2e35153cf84545d0"></a>

## getRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/pages/sdui/OrganizationModelRefreshQueryProvider;->getRequest(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationalPageUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerOrganizationDashOrganizationalPages.d8f85bcbb3759251055cc9ba82b3e9a6`.
Response fields: `organizationDashOrganizationalPagesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPage;`. See the model inventory for field types.

<a id="7cbe481ecdc0b7a8"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/topcard/FollowItemClosure$$ExternalSyntheticLambda0;->onClick(Landroid/content/DialogInterface;I)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/profile/toplevel/topcard/ProfileTopCardFeature;`. See the model inventory for field types.

<a id="a0adf3bdc35f615f"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="607ef24b8ea4c67f"></a>

## getDataBinder

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/pages/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="69aa3b269745cf62"></a>

## getDataBinder

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/pages/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="5e85155ece5ea020"></a>

## internalGetViewDataBinding0$13

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/pages/view/DataBinderMapperImpl;->internalGetViewDataBinding0$13(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="083cd8750b95d165"></a>

## internalGetViewDataBinding1$13

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/pages/view/DataBinderMapperImpl;->internalGetViewDataBinding1$13(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="e62fcfa3285d5fab"></a>

## internalGetViewDataBinding2$6

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/pages/view/DataBinderMapperImpl;->internalGetViewDataBinding2$6(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="10e65c71887110da"></a>

## internalGetViewDataBinding3$4

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/pages/view/DataBinderMapperImpl;->internalGetViewDataBinding3$4(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="bf288294b83f9985"></a>

## internalGetViewDataBinding4$3

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/pages/view/DataBinderMapperImpl;->internalGetViewDataBinding4$3(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="1e495a9ccf4ec49d"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="1218a09940cc5236"></a>

## getDataBinder

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/pages/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="1acbd071a0784402"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailFeature$$ExternalSyntheticLambda4;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pages/workemail/WorkEmailFeature;`. See the model inventory for field types.

<a id="21420385da088969"></a>

## organizationEmailVerifications

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailFeature;->organizationEmailVerifications(Ljava/lang/String;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pages/workemail/WorkEmailFeature;`. See the model inventory for field types.

<a id="62ae76f37399eea3"></a>

## onKey

DEX: `classes5.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailInputPresenter$$ExternalSyntheticLambda2;->onKey(Landroid/view/View;ILandroid/view/KeyEvent;)Z
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/59`, `https://www.linkedin.com/help/linkedin/ask/cp-master`.

<a id="0ead1380155d357f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailInputPresenter$createEmailVerificationSubtitle$1;-><init>(Lcom/linkedin/android/pages/workemail/WorkEmailInputPresenter;Lcom/linkedin/android/pages/view/databinding/WorkEmailInputBinding;Lcom/linkedin/android/litrackinglib/metric/Tracker;[Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/59`.

<a id="00fadfeed99d4774"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailInputPresenter$createEmailVerificationSubtitle$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/59`.

<a id="68eb516fb1a50480"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailInputPresenter$setupEmailUsageInformation$1;-><init>(Lcom/linkedin/android/pages/workemail/WorkEmailInputPresenter;Lcom/linkedin/android/pages/view/databinding/WorkEmailInputBinding;Lcom/linkedin/android/litrackinglib/metric/Tracker;[Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/ask/cp-master`.

<a id="7981ffea363740b4"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailInputPresenter$setupEmailUsageInformation$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/ask/cp-master`.

<a id="d3ecce985ab890bb"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailRepository$verifyOrganizationEmail$1;-><init>(Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/workemail/WorkEmailRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="52c3bf36db05cf8f"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailRepository$verifyOrganizationEmail$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `HIRING_DASH_ORGANIZATION_EMAIL_VERIFICATION`, `HIRING_DASH_ORGANIZATION_MEMBER_VERIFICATION`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OrganizationEmailVerification;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="a0eac6e01b5325b0"></a>

## onCreate

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pages/workemail/WorkEmailUsageInfoBottomSheetFragment;->onCreate(Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/59`, `https://www.linkedin.com/mypreferences/m/settings/discover-me-by-email-address`, `https://www.linkedin.com/psettings/visibility/email`.
