# learning: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [fetchDashVideo](#3ae37dd637111f06) | arg0: com.linkedin.android.learning.LearningContentVideoListItemViewData, arg1: androidx.lifecycle.LifecycleOwner |  |
| [onClick](#84c0b57c4a9448b8) | arg0: android.view.View | COMPANY_DASH_LANDING_PAGE |
| [hashCode](#8ff7fc4c015c7cfb) |  |  |
| [<clinit>](#1f6940c67cf4e50d) |  |  |
| [onClick](#e34e256fc51e793f) | arg0: android.view.View |  |
| [getRequestForPage](#58a83c001a11aff6) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerFeedDashProfileUpdates.1d5b78d08a87d2367604ab284efe1f1a, voyagerFeedDashProfileUpdates.6d854fab352bd47d28325b6abb93c6e8, voyagerFeedDashProfileUpdates.8f803ebb60ca03b522e43c9a46dd539b, voyagerGroupsDashGroups.65aec64d9bc8a2e2a28d72b3ba479582, voyagerHiringDashHirerJobPostingCards.e652856190af221271d6616c2c487169, voyagerHiringDashJobHiringSocialHirersCards.863103b9360fb14e4b6d70db2d37cc1c, voyagerIdentityDashGameConnectionsEntities.77d13075f0531c11633ac86e4b3e4027, voyagerIdentityDashProfiles.f090b30e37159ec3207c6cddb0b675d3, voyagerJobsDashJobCards.299f84c86904873fe1971dbe34f2817f, voyagerJobsDashJobCards.d6f2b584e7e5d916728aa60112aa9df1, voyagerJobsDashSearchFilterClustersResource.205cef2cb339e42da451d785cd222356, voyagerMarketplacesDashMarketplaceProjectProposals.f277a0764ca2d36ce05a2101b18148c5, voyagerOnboardingDashOnboardingInsights.01266bd76110e29096d7e33b7b3a7ee9, voyagerOrganizationDashFollowers.205257cfbe73416a7ca847156f169d92, voyagerOrganizationDashFollowers.a4a25d1aa2815b3d939fd513414ca15c, voyagerOrganizationDashNotificationCards.65274c52b210b6b41f994a5ec7164e1e, voyagerOrganizationDashProducts.e24860a6d9d3dac4566286f021865fcc, voyagerSearchDashClusters.e024b649d5814853d96a99a16f3d7cbd, voyagerSocialDashPollVotes.11751e23a3225db3d2681834428fa4cd |
| [<init>](#6541d6f532c3a0f2) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.Object, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: int |  |
| [<init>](#0077f721498ef4b2) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.Object, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: int |  |
| [<init>](#238dfecf0bc80caa) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.lang.Object, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: int |  |
| [<init>](#d3396d455b859fe0) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: org.json.JSONObject, arg4: java.lang.String, arg5: androidx.collection.ArrayMap |  |
| [<init>](#260910f298dd492f) | arg0: com.linkedin.android.growth.onboarding.ProfileEntityRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Education, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#63448dcc0f0d6c69) | arg0: com.linkedin.android.growth.onboarding.ProfileEntityRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Position, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#7892ef8a5b70b554) | arg0: com.linkedin.android.hiring.claimjob.ClaimJobRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#cfdbaf6438dbc4c2) | arg0: com.linkedin.android.hiring.jobcreate.JobPostingSubmitRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobPostingForUpdateWithId, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#5a14f8682ff60da7) | arg0: com.linkedin.android.hiring.jobcreate.JobPostingSubmitRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#eda2b8ced90f7de3) | arg0: com.linkedin.android.hiring.jobcreate.JobPostingValidateRepository, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#2f09d74f6f50919a) | arg0: com.linkedin.android.learning.LearningRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#25b300d94121d5e5) | arg0: com.linkedin.android.marketplaces.servicemarketplace.ServiceMarketplaceSkillRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#70ac8a9c02494ca5) | arg0: com.linkedin.android.marketplaces.servicemarketplace.marketplaceproject.MarketplaceProjectDetailsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String |  |
| [<init>](#7e9cb6f2b871e86d) | arg0: com.linkedin.android.marketplaces.servicemarketplace.ratingandreview.ClientListRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#2ceafcc6d370997a) | arg0: com.linkedin.android.marketplaces.servicemarketplace.ratingandreview.ReviewCardRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.pegasus.gen.common.Urn |  |
| [<init>](#ba0d69db7ed38fda) | arg0: com.linkedin.android.marketplaces.servicemarketplace.sellermanagement.MarketplaceProviderProposalSubmissionRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#1fe538de21d25648) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesViewRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#c6d71de18d284e5e) | arg0: com.linkedin.android.media.framework.repository.MediaThemeRepositoryImpl, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#e97f513a162e75ab) | arg0: com.linkedin.android.messaging.link.MessagingLinkUnrollingRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#f71727538f585f49) | arg0: com.linkedin.android.messaging.sponsored.SponsoredMessagingRepository, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.semaphore.ContentSource, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#f8cd075b396f7eba) | arg0: com.linkedin.android.messaging.videomeeting.MessagingCreateVideoMeetingRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d13e7a099104127b) | arg0: com.linkedin.android.mynetwork.abi.AbiRepository, arg1: java.lang.String, arg2: java.util.List, arg3: java.lang.String, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#24c6b49ba594d9ed) | arg0: com.linkedin.android.mynetwork.invitations.InvitationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.util.ArrayList, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#faa2ec78f06e2646) | arg0: java.lang.String, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.media.pages.peek.ActorPeekRepository, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentCollectionsContentType, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: androidx.collection.ArrayMap, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#e38551851a4d808e) | arg0: java.lang.String, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.media.pages.peek.ActorPeekRepository, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.organizationfeed.OrganizationalPageFeedFilterType, arg5: androidx.collection.ArrayMap, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#3271e429bc3d06d4) |  | GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTION_STATUS, JOBS_DASH_JOB_POSTING, JOBS_JOB_POSTINGS, LEARNING_COURSES, MARKETPLACES_PROPOSAL_SUBMISSION_FORM, PROFILE_DASH_EDUCATIONS, PROFILE_DASH_POSITIONS, voyagerContactsDashDeviceUploadedContacts.90efc8aabafc3e02c274f9457c58e2d0, voyagerContentcreationDashUpdateUrlPreview.8aee247b670f2afd97041b81d6cf25e7, voyagerFeedDashFeedbackForm.f584c7c0f8c7985a88b47ef2b2f4001e, voyagerFeedDashOrganizationalPageUpdates.1d1fb616bb77ec0555550e4a42517425, voyagerFeedDashProfileContentViewModels.5cd79f01114a0cafbc583fc6c769e6b3, voyagerFeedDashVideoThemes.d4a6a524ec6ed488dc9abad4e719d1a5, voyagerHiringDashJobPostingNextBestActions.0b7520ae78954b92ef9292b13344cf29, voyagerIdentityDashProfilePhotoGeneration.178e7ce780ce445f139c6cd4a706c6a4, voyagerLearningDashLearningCourses.ef3390af72a4d0c29c1a01b47693f64f, voyagerMarketplacesDashMarketplacesNavigation.f2e664e390ac1192c2914a6a3366a527, voyagerMarketplacesDashMiniServicesPageForm.a4d8af4b934fe23fec4cbb88a362880f, voyagerMarketplacesDashProjectMessageCards.fe7b454abf3c83bb41e591cf78735b1c, voyagerMarketplacesDashReviewInvitationForm.027ce487ba011cc2b47b72ca3954d4b2, voyagerMarketplacesDashServiceMarketplaceSkills.ed2eb80d47c52ca68174fc3aa3134c26, voyagerMessagingDashConversationVideoConferenceAccess.8d050de3aad68e64c87c4ff424b42c08 |
| [<init>](#898a3f4eccf426b2) | arg0: com.linkedin.android.learning.LearningRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#c3c643c3b56c6bbb) | arg0: com.linkedin.android.learning.LearningRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#dccc2b2d87e6503f) |  | LEARNING_COURSES, voyagerLearningDashLearningVideoPlayMetadata.9e5c3560d49a8e7dabb4e720ea2cc2e0 |
| [<init>](#039d21db2da1d67e) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.Object, arg3: int |  |
| [<init>](#704e24f4431de154) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.Object, arg4: int |  |
| [<init>](#f958e1ad9018206d) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: java.lang.Object, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: int |  |
| [<init>](#5d7688e99ac88df3) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: java.lang.String, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: int |  |
| [<init>](#6a0657eadd8ad7fe) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.pegasus.gen.voyager.growth.invitation.NormInvitation, arg2: java.lang.String |  |
| [<init>](#e0d83c944bb7aff0) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.pegasus.gen.voyager.relationships.shared.pymk.PeopleYouMayKnow, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#6916d6e609337f9d) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: java.lang.String, arg4: java.lang.String |  |
| [<init>](#24793f18afae0c0f) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.notifications.edgesetting.EdgeSetting |  |
| [<init>](#ee12dc036a7e722e) | arg0: com.linkedin.android.groups.dash.pinpost.GroupsPinPostRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String |  |
| [<init>](#8f915de5d487753d) | arg0: com.linkedin.android.growth.onboarding.DashGeoRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#011c9175b7d48777) | arg0: com.linkedin.android.growth.onboarding.EmailRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#2f23bcca1a551790) | arg0: com.linkedin.android.growth.onboarding.EmploymentTypeRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#12e9ee5dbc261042) | arg0: com.linkedin.android.hiring.opento.ManageHiringOpportunitiesRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#ba8a23bf400eb0ac) | arg0: com.linkedin.android.infra.settings.MySettingsRepositoryImpl, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#1be77e7658a1ff72) | arg0: com.linkedin.android.landingpages.LandingPagesRepository, arg1: java.lang.String, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#2ad30b092bfab777) | arg0: com.linkedin.android.messaging.repo.ComposeRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9ae0660f9193c512) | arg0: com.linkedin.android.messaging.repo.FeedLeadGenFormRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#966869b4fcea47cd) | arg0: com.linkedin.android.messaging.videomeeting.MessagingCreateVideoMeetingRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#703e3c255040f172) | arg0: com.linkedin.android.pages.OrganizationActorDataManager, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.OrganizationPermissionsForInput |  |
| [<init>](#8d66b5136d8d58c4) | arg0: com.linkedin.android.pages.admin.OrganizationLeadAnalyticsRepository, arg1: java.lang.String, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#3b5cd969c2fd63af) | arg0: com.linkedin.android.premium.value.smallbusiness.trendingcontent.TrendingContentPageHeaderRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#5cf591ba9bab7d6f) | arg0: com.linkedin.android.profile.components.games.GamesRepositoryImpl, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#516b614279b4853d) | arg0: com.linkedin.android.profile.components.view.ProfileActionComponentRepositoryImpl, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#45c2f6e40a35f247) |  | DASH_JOB_OPEN_TO_HIRING_SHOW_CASE, MEMBER_EMAIL_ADDRESS, PROFILE_DASH, PROFILE_DASH_EMPLOYMENT_TYPES, PROFILE_ENDORSEMENTS, voyagerDashGeo.781f6336e2ae2c63b5c4e4d4adac54f9, voyagerGroupsDashGroupPostPinsV2.0255ce7292f5e3983a838bebe3e06411, voyagerIdentityDashOpenToCards.b8559d680dac2d9072eb39020d28c983, voyagerIdentityDashProfileCards.97261cde2902cd975ba91ae52bfc3127, voyagerIdentityDashProfiles.c373419325b0571f409fac35a93e7353, voyagerLearningDashLearningPaths.ded3c3756e9a7690e62197cddcb8ce6c, voyagerMessagingDashCredits.5b198f2bc2ac0933bc794c1dc3f85f0c, voyagerMessagingDashMessengerThirdPartyMedia.6edd842789cd09c1382ed0466621628b, voyagerMessagingDashSecondaryInbox.94929c7049f97e84ae71cde84b1dd048, voyagerMessagingDashVirtualMeetingProvider.d7ed9cacc018c56e11ef4bc660e655be, voyagerNewsDashStorylines.685a6a4399c94330004baae62dfdf893, voyagerOnboardingDashOnboardingStep.e6c1d03efb8d6e27afdb3e84a73326b2, voyagerOrganizationDashLeadAnalytics.a77cf317d588721877817a30ba05ba68, voyagerPremiumDashAssessments.072df865d807477f338ae2c17976d837, voyagerPremiumDashInterviewPrepWelcomeModal.c7d09a987d6f0249061114e834423df3, voyagerPremiumDashPremiumPageHeaders.62b029b8ce30a19e3ee619c9ebaaa500 |
| [onRefresh](#44e24fedac484159) |  |  |
| [<init>](#dc586f02408ca47d) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.lang.String, arg3: java.lang.String, arg4: int |  |
| [copy$default](#47e3e879ebcfca1d) | arg0: com.linkedin.android.learning.WatchpadInitializationRequestData, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: int |  |
| [<clinit>](#a3d30d96f8fde541) |  | voyagerLearningDashLearningCourses.1b96d1945f24bbf0a53738b492553e8a, voyagerLearningDashLearningCourses.71cecb3efc09c445fe9ce06a5448e37a, voyagerLearningDashLearningCourses.ef3390af72a4d0c29c1a01b47693f64f, voyagerLearningDashLearningPaths.ded3c3756e9a7690e62197cddcb8ce6c, voyagerLearningDashLearningVideoPlayMetadata.60153580acb0fb61640120ff01a543e1, voyagerLearningDashLearningVideoPlayMetadata.9e5c3560d49a8e7dabb4e720ea2cc2e0, voyagerLearningDashLearningVideos.2c68732b9844591a6d00e2d68ea2737e, voyagerLearningDashReviews.a78911f5ed272b00cea30a2313d58d8c |
| [<init>](#3b50e19b22da85fc) |  |  |
| [learningReviewsByFindByCourse](#f43d4b7b3842e443) | arg0: java.lang.String, arg1: java.lang.Integer, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.learning.ratingAndReviews.ReviewFilterType, arg3: java.lang.Integer | voyagerLearningDashReviews.a78911f5ed272b00cea30a2313d58d8c |
| [learningVideoPlayMetadataByVideo](#1e7ce7f7c8cebb1b) | arg0: java.lang.String | voyagerLearningDashLearningVideoPlayMetadata.60153580acb0fb61640120ff01a543e1 |
| [<init>](#a94a814fe9763c49) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: com.linkedin.android.learning.jobpreferences.internalpreferences.InternalPreferencesTransformer, arg2: java.lang.String, arg3: com.linkedin.android.infra.CachedModelStore, arg4: com.linkedin.android.learning.jobpreferences.internalpreferences.InternalPreferencesRepository, arg5: com.linkedin.android.forms.FormsSavedState, arg6: com.linkedin.android.careers.jobdetail.JobDetailSectionPreferenceHubRefreshSignaler, arg7: com.linkedin.android.profile.components.ProfileRefreshSignaler |  |
| [onClick](#d3ba5ef864ddc9ef) | arg0: android.content.DialogInterface, arg1: int |  |
| [access$triggerSaveInternalPreferences](#200cdfc41ed4e9dd) | arg0: com.linkedin.android.learning.jobpreferences.internalpreferences.InternalPreferencesPresenter, arg1: com.linkedin.android.learning.jobpreferences.internalpreferences.InternalPreferencesViewData | voyagerJobsDashInternalMobilityPreference.458c21adeb552d7fa205abf5a6434f71 |
| [<init>](#f75de4276d578bd7) | arg0: com.linkedin.android.learning.jobpreferences.internalpreferences.InternalPreferencesRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String, arg4: int |  |
| [getDataManagerRequest](#09420162ad11f923) |  | voyagerJobsDashInternalMobilityPreference.5bae5bd18f37b20160930c1be0a59395, voyagerJobsDashInternalMobilityPreference.f0e2c77dc9c9586276663cfe3b65fc3f |
| [<init>](#0b63b2eabed34461) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.learning.jobpreferences.internalpreferences.OpenToInternalPreferencesTransformer, arg4: com.linkedin.android.learning.jobpreferences.internalpreferences.OpenToInternalPreferencesRepository |  |
| [<clinit>](#366a55f897bd2684) |  |  |
| [getDataBinder](#3a0cb42265dde35d) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#fee8d191ac1688d7) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |
| [<clinit>](#044f51df7d966fa7) |  |  |
| [getDataBinder](#dcc7786a48e63f85) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<init>](#81758dc163ba2b84) | arg0: android.os.Bundle, arg1: com.linkedin.android.infra.CachedModelStore, arg2: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg3: com.linkedin.android.feed.framework.update.UpdateTransformer$Factory, arg4: com.linkedin.android.learning.watchpad.LearningUpdateTransformer, arg5: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg6: java.lang.String, arg7: com.linkedin.android.rumclient.RumSessionProvider, arg8: kotlin.coroutines.CoroutineContext, arg9: com.linkedin.android.learning.LearningRepository |  |
| [onChanged](#8e01d8b91ca1b141) | arg0: java.lang.Object |  |

<a id="3ae37dd637111f06"></a>

## fetchDashVideo

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningContentCourseFeature;->fetchDashVideo(Lcom/linkedin/android/learning/LearningContentVideoListItemViewData;Landroidx/lifecycle/LifecycleOwner;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideo;`. See the model inventory for field types.

<a id="84c0b57c4a9448b8"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningContentOverlay$1;->onClick(Landroid/view/View;)V
```

Central routes: `COMPANY_DASH_LANDING_PAGE`.
Model declarations: `Lcom/linkedin/android/careers/company/CareersTrackingViewData;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantItemViewData;`, `Lcom/linkedin/android/hiring/opento/HiringPartnerItemViewData;`, `Lcom/linkedin/android/hiring/promote/JobPromotionBottomButtonCardViewData;`, `Lcom/linkedin/android/hiring/shared/NextStepPromoteJobViewData;`, `Lcom/linkedin/android/landingpages/LandingPagesShareProfileViewData;`, `Lcom/linkedin/android/landingpages/LandingPagesStickyButtonViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/showcase/ServicesPageViewSectionsShowcaseViewData;`, `Lcom/linkedin/android/messaging/mentions/MessagingPeopleViewData;`, `Lcom/linkedin/android/messaging/messagelist/MessagingFileAttachmentViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobBudgetRecommendation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingNextBestAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobFeatureBudget;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/ClientActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/EntityAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/EntityActionDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceActionDetailsUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceActionV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageVariablesTypeUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessagingParticipant;`, `Lcom/linkedin/android/pegasus/gen/messenger/OrganizationParticipantInfo;`, `Lcom/linkedin/android/pegasus/gen/messenger/ParticipantTypeUnion;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/merged/gen/common/MoneyAmount;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="8ff7fc4c015c7cfb"></a>

## hashCode

DEX: `classes4.dex`. Return: `int`.

```text
Lcom/linkedin/android/learning/LearningCourseCheckoutRequestModel;->hashCode()I
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/payments/purchase/destRedirectUrl`.

<a id="1f6940c67cf4e50d"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningPlaylistMediaFetcher;-><clinit>()V
```

Response fields: `learningDashLearningVideoPlayMetadataByVideo`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideoPlayMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="e34e256fc51e793f"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningPreviewListFragment$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```


<a id="58a83c001a11aff6"></a>

## getRequestForPage

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/learning/LearningRepository$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `trackingParams` | `register:v11` | Unknown |
| `urn` | `toString(register:v10)` | Unknown |
| `useCase` | `register:v9` | Unknown |
| `gameUrn` | `toString(register:v11)` | Unknown |
| `gameUrn` | `register:v11` | Unknown |
| `organizationProductStates` | `register:v10` | Unknown |
| `secondaryPaginationStart` | `register:v3` | Unknown |
| `types` | `register:v10` | Unknown |
| `groupingType` | `register:v11` | Unknown |
| `organizationUrn` | `toString(register:v10)` | Unknown |
| `organizationalPageUrn` | `toString(register:v11)` | Unknown |
| `followerType` | `register:v10` | Unknown |
| `organizationId` | `register:v11` | Unknown |
| `marketplaceProjectUrn` | `register:v11` | Unknown |
| `jobPosting` | `toString(register:v11)` | Unknown |
| `organizationalUrn` | `register:v11` | Unknown |
| `jobStates` | `register:v15` | Unknown |
| `facetValue` | `register:v11` | Unknown |
| `insightType` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingInsightType;->JOB_TITLE_INSIGHT Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingInsightType;` | Unknown |
| `geo` | `register:v10` | Unknown |
| `companyUrn` | `valueOf(register:v11)` | Unknown |
| `titlePrefix` | `register:v10` | Unknown |
| `excludeSharedJobsInProfile` | `register:v0` | Unknown |
| `membershipStatuses` | `register:v10` | Unknown |
| `pollOptionUrn` | `register:v15` | Unknown |
| `organizationActorUrn` | `register:v5` | Unknown |
| `deepLinkUrl` | `register:v11` | Unknown |
| `includeJobState` | `field:Ljava/lang/Boolean;->TRUE Ljava/lang/Boolean;` | Unknown |
| `filters` | `register:v10` | Unknown |
| `keywords` | `register:v11` | Unknown |

Persisted queries: `voyagerFeedDashProfileUpdates.1d5b78d08a87d2367604ab284efe1f1a`, `voyagerFeedDashProfileUpdates.6d854fab352bd47d28325b6abb93c6e8`, `voyagerFeedDashProfileUpdates.8f803ebb60ca03b522e43c9a46dd539b`, `voyagerGroupsDashGroups.65aec64d9bc8a2e2a28d72b3ba479582`, `voyagerHiringDashHirerJobPostingCards.e652856190af221271d6616c2c487169`, `voyagerHiringDashJobHiringSocialHirersCards.863103b9360fb14e4b6d70db2d37cc1c`, `voyagerIdentityDashGameConnectionsEntities.77d13075f0531c11633ac86e4b3e4027`, `voyagerIdentityDashProfiles.f090b30e37159ec3207c6cddb0b675d3`, `voyagerJobsDashJobCards.299f84c86904873fe1971dbe34f2817f`, `voyagerJobsDashJobCards.d6f2b584e7e5d916728aa60112aa9df1`, `voyagerJobsDashSearchFilterClustersResource.205cef2cb339e42da451d785cd222356`, `voyagerMarketplacesDashMarketplaceProjectProposals.f277a0764ca2d36ce05a2101b18148c5`, `voyagerOnboardingDashOnboardingInsights.01266bd76110e29096d7e33b7b3a7ee9`, `voyagerOrganizationDashFollowers.205257cfbe73416a7ca847156f169d92`, `voyagerOrganizationDashFollowers.a4a25d1aa2815b3d939fd513414ca15c`, `voyagerOrganizationDashNotificationCards.65274c52b210b6b41f994a5ec7164e1e`, `voyagerOrganizationDashProducts.e24860a6d9d3dac4566286f021865fcc`, `voyagerSearchDashClusters.e024b649d5814853d96a99a16f3d7cbd`, `voyagerSocialDashPollVotes.11751e23a3225db3d2681834428fa4cd`.
Response fields: `feedDashProfileUpdatesByMemberComments`, `feedDashProfileUpdatesByMemberReactions`, `feedDashProfileUpdatesByMemberShareFeed`, `groupsDashGroupsByMember`, `hiringDashHirerJobPostingCardsByCriteria`, `hiringDashJobHiringSocialHirersCardsByJobPosting`, `identityDashGameConnectionsEntitiesByYetToPlay`, `identityDashProfilesByGroupingTypeAndOrganization`, `jobsDashJobCardsByJobSearchDeepLink`, `jobsDashJobCardsByJobTitlePrefixAndCompanySearch`, `jobsDashSearchFilterClustersResourceByAll`, `marketplacesDashMarketplaceProjectProposalsByMarketplaceProject`, `onboardingDashOnboardingInsightsByFindByInsightType`, `organizationDashFollowersByOrganization`, `organizationDashFollowersByOrganizationalPage`, `organizationDashNotificationCardsByNotifications`, `organizationDashProductsByOrganization`, `searchDashClustersByEntityAdditional`, `socialDashPollVotesByPollAndOption`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/HirerJobPostingCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobHiringSocialHirersCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/JobSearchMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/RevieweeUrnUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposal;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingInsight;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingInsightType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/FollowersMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationFollower;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/companyinsights/CompanyInsightsType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchFilterCluster;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/PollVote;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="6541d6f532c3a0f2"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="0077f721498ef4b2"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="238dfecf0bc80caa"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="d3396d455b859fe0"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Ljava/lang/String;Landroidx/collection/ArrayMap;)V
```


<a id="260910f298dd492f"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/growth/onboarding/ProfileEntityRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Education;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="63448dcc0f0d6c69"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/growth/onboarding/ProfileEntityRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Position;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="7892ef8a5b70b554"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/hiring/claimjob/ClaimJobRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="cfdbaf6438dbc4c2"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/hiring/jobcreate/JobPostingSubmitRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingForUpdateWithId;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="5a14f8682ff60da7"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/hiring/jobcreate/JobPostingSubmitRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="eda2b8ced90f7de3"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/hiring/jobcreate/JobPostingValidateRepository;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="2f09d74f6f50919a"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/learning/LearningRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="25b300d94121d5e5"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/ServiceMarketplaceSkillRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="70ac8a9c02494ca5"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProjectDetailsRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="7e9cb6f2b871e86d"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ClientListRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="2ceafcc6d370997a"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewCardRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```


<a id="ba0d69db7ed38fda"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceProviderProposalSubmissionRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="1fe538de21d25648"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="c6d71de18d284e5e"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/media/framework/repository/MediaThemeRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="e97f513a162e75ab"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/messaging/link/MessagingLinkUnrollingRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f71727538f585f49"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/messaging/sponsored/SponsoredMessagingRepository;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/semaphore/ContentSource;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="f8cd075b396f7eba"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d13e7a099104127b"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/mynetwork/abi/AbiRepository;Ljava/lang/String;Ljava/util/List;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="24c6b49ba594d9ed"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Lcom/linkedin/android/mynetwork/invitations/InvitationsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="faa2ec78f06e2646"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/media/pages/peek/ActorPeekRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;Lcom/linkedin/android/pegasus/gen/common/Urn;Landroidx/collection/ArrayMap;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="e38551851a4d808e"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;-><init>(Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/media/pages/peek/ActorPeekRepository;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organizationfeed/OrganizationalPageFeedFilterType;Landroidx/collection/ArrayMap;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="3271e429bc3d06d4"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/learning/LearningRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entryPoint` | `field:Lcom/linkedin/android/mynetwork/invitations/InvitationsRepository;->pemTracker Lcom/linkedin/android/pem/PemTracker;` | Unknown |
| `rawContacts` | `register:v8` | Unknown |
| `transactionId` | `register:v15` | Unknown |
| `conferenceUrn` | `toString(register:v11)` | Unknown |
| `conversationUrn` | `toString(generateRequestBuilder(field:Lcom/linkedin/android/mynetwork/abi/AbiRepository;->graphQLClient Lcom/linkedin/android/mynetwork/graphql/MynetworkGraphQLClient;,new:Lcom/linkedin/graphql/client/Query;.setQueryName(UploadContacts)))` | Unknown |
| `sponsoredCreativeUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository;->messengerGraphQLClient Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;,m(field:Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository;->messengerGraphQLClient Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;,voyagerMe` | Unknown |
| `contentSource` | `register:v15` | Unknown |
| `marketplaceProjectMessageCardUrn` | `toString(register:v11)` | Unknown |
| `url` | `register:v2` | Unknown |
| `authorizedEntity` | `register:v14` | Unknown |
| `contentType` | `register:v8` | Unknown |
| `profileUrn` | `toString(register:v11)` | Unknown |
| `isLookBackWindowEnabled` | `field:Ljava/lang/Boolean;->FALSE Ljava/lang/Boolean;` | Unknown |
| `start` | `valueOf(register:v17)` | Unknown |
| `pageIdOrVanityName` | `build(register:v2)` | Unknown |
| `filter` | `register:v8` | Unknown |
| `imageAssetUrn` | `valueOf(register:v11)` | Unknown |
| `backgroundType` | `register:v15` | Unknown |
| `videoThemeUrn` | `toString(register:v11)` | Unknown |
| `shareUrn` | `toString(register:v15)` | Unknown |
| `vanityName` | `register:v0` | Unknown |
| `source` | `generateRequestBuilder(register:v1,register:v2)` | Unknown |
| `companyUrn` | `register:v11` | Unknown |
| `relatedServiceSkill` | `register:v0` | Unknown |
| `engagementId` | `attachGraphQLPemTracking(field:Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalRelatedServiceRepository;->pemTracker Lcom/linkedin/android/pem/PemTracker;,generateRequestBuilder(field:Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalRelatedServiceRepository;->marketplacesGraphQLClient Lcom/linkedin/android/marketp` | Unknown |
| `opportunityId` | `register:v11` | Unknown |
| `jobPosting` | `toString(register:v11)` | Unknown |
| `lyndaVideoUrn` | `toString(register:v11)` | Unknown |

Central routes: `GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTION_STATUS`, `JOBS_DASH_JOB_POSTING`, `JOBS_JOB_POSTINGS`, `LEARNING_COURSES`, `MARKETPLACES_PROPOSAL_SUBMISSION_FORM`, `PROFILE_DASH_EDUCATIONS`, `PROFILE_DASH_POSITIONS`.
Persisted queries: `voyagerContactsDashDeviceUploadedContacts.90efc8aabafc3e02c274f9457c58e2d0`, `voyagerContentcreationDashUpdateUrlPreview.8aee247b670f2afd97041b81d6cf25e7`, `voyagerFeedDashFeedbackForm.f584c7c0f8c7985a88b47ef2b2f4001e`, `voyagerFeedDashOrganizationalPageUpdates.1d1fb616bb77ec0555550e4a42517425`, `voyagerFeedDashProfileContentViewModels.5cd79f01114a0cafbc583fc6c769e6b3`, `voyagerFeedDashVideoThemes.d4a6a524ec6ed488dc9abad4e719d1a5`, `voyagerHiringDashJobPostingNextBestActions.0b7520ae78954b92ef9292b13344cf29`, `voyagerIdentityDashProfilePhotoGeneration.178e7ce780ce445f139c6cd4a706c6a4`, `voyagerLearningDashLearningCourses.ef3390af72a4d0c29c1a01b47693f64f`, `voyagerMarketplacesDashMarketplacesNavigation.f2e664e390ac1192c2914a6a3366a527`, `voyagerMarketplacesDashMiniServicesPageForm.a4d8af4b934fe23fec4cbb88a362880f`, `voyagerMarketplacesDashProjectMessageCards.fe7b454abf3c83bb41e591cf78735b1c`, `voyagerMarketplacesDashReviewInvitationForm.027ce487ba011cc2b47b72ca3954d4b2`, `voyagerMarketplacesDashServiceMarketplaceSkills.ed2eb80d47c52ca68174fc3aa3134c26`, `voyagerMessagingDashConversationVideoConferenceAccess.8d050de3aad68e64c87c4ff424b42c08`.
Response fields: `contentcreationDashUpdateUrlPreviewByUrl`, `doQueueVideoForReviewFeedDashVideoThemes`, `doUploadContactsContactsDashDeviceUploadedContacts`, `feedDashFeedbackFormByFeedbackForSponsoredContent`, `feedDashOrganizationalPageUpdatesByFindOrganizationalPageFeedByIdentifier`, `feedDashProfileContentViewModelsByContentType`, `hiringDashJobPostingNextBestActionsByCriteria`, `identityDashProfilePhotoGenerationByImageAssetUrn`, `learningDashLearningCoursesByLyndaVideo`, `marketplacesDashMarketplacesNavigationByMarketplacesNavigationComponent`, `marketplacesDashMiniServicesPageFormBySourceForCompany`, `marketplacesDashProjectMessageCardsById`, `marketplacesDashReviewInvitationFormByMarketplaceProjectProposal`, `marketplacesDashServiceMarketplaceSkillsByRelatedServiceSkill`, `messagingDashConversationVideoConferenceAccessByConversationAndConference`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contacts/DeviceUploadedContactsResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/IngestedContentAuthorizedEntityForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/IngestedContentAuthorizedEntityUnionForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/UpdateUrlPreview;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/FeedbackForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingNextBestAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingNextBestActionsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/photogeneration/ProfilePhotoGenerationResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourseCheckoutInformation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplacesNavigationComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ServiceMarketplaceSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/messagecards/MarketplaceProjectMessageCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProject;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/MiniServicesPageForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationFormMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/ConversationVideoConferenceAccess;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageProfileUrlPathType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageUniqueIdentifierForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageVanityUUIdForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviteeSuggestionStatus;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/payments/purchase/destRedirectUrl`.

<a id="898a3f4eccf426b2"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$3;-><init>(Lcom/linkedin/android/learning/LearningRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="c3c643c3b56c6bbb"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$3;-><init>(Lcom/linkedin/android/learning/LearningRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="dccc2b2d87e6503f"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/learning/LearningRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `videoUrn` | `singleton(field:Lcom/linkedin/android/learning/LearningPemMetadata;->WATCHPAD_FETCH_VIDEO Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)` | Unknown |

Central routes: `LEARNING_COURSES`.
Persisted queries: `voyagerLearningDashLearningVideoPlayMetadata.9e5c3560d49a8e7dabb4e720ea2cc2e0`.
Response fields: `learningDashLearningVideoPlayMetadataByNextVideo`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideoPlayMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/UnlockCourseResponse;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="039d21db2da1d67e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/Object;I)V
```


<a id="704e24f4431de154"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/Object;I)V
```


<a id="f958e1ad9018206d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Ljava/lang/Object;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="5d7688e99ac88df3"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="6a0657eadd8ad7fe"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation;Ljava/lang/String;)V
```


<a id="e0d83c944bb7aff0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/pymk/PeopleYouMayKnow;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="6916d6e609337f9d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="24793f18afae0c0f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;)V
```


<a id="ee12dc036a7e722e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="8f915de5d487753d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/growth/onboarding/DashGeoRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="011c9175b7d48777"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/growth/onboarding/EmailRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="2f23bcca1a551790"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/growth/onboarding/EmploymentTypeRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="12e9ee5dbc261042"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/hiring/opento/ManageHiringOpportunitiesRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="ba8a23bf400eb0ac"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/infra/settings/MySettingsRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="1be77e7658a1ff72"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/landingpages/LandingPagesRepository;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="2ad30b092bfab777"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/messaging/repo/ComposeRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9ae0660f9193c512"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/messaging/repo/FeedLeadGenFormRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="966869b4fcea47cd"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="703e3c255040f172"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/pages/OrganizationActorDataManager;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPermissionsForInput;)V
```


<a id="8d66b5136d8d58c4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/pages/admin/OrganizationLeadAnalyticsRepository;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3b5cd969c2fd63af"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/premium/value/smallbusiness/trendingcontent/TrendingContentPageHeaderRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="5cf591ba9bab7d6f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="516b614279b4853d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;-><init>(Lcom/linkedin/android/profile/components/view/ProfileActionComponentRepositoryImpl;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="45c2f6e40a35f247"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/learning/LearningRepository$5;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organization` | `generateRequestBuilder(field:Lcom/linkedin/android/premium/value/smallbusiness/trendingcontent/TrendingContentPageHeaderRepository;->premiumGraphQLClient Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;,m(field:Lcom/linkedin/android/premium/value/smallbusiness/trendingcontent/TrendingContentPageHeaderRepository;->premiumGraphQLClient Lcom/linkedin/android/premium/graphql/PremiumGraphQLC` | Unknown |
| `keyword` | `register:v10` | Unknown |
| `vieweeProfileUrn` | `createPageInstanceHeader(leadGenFormById(field:Lcom/linkedin/android/messaging/repo/FeedLeadGenFormRepository;->revenueGraphQLClient Lcom/linkedin/android/revenue/graphql/RevenueGraphQLClient;,toString(register:v9)))` | Unknown |
| `currentStepType` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;->OPEN_TO_JOB_OPPORTUNITY_BASIC Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;` | Unknown |
| `formElementInputs` | `toFormElementInputForInputList(createPageInstanceHeader(register:v9))` | Unknown |
| `groupUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/growth/onboarding/OnboardingDashRepositoryImpl;->growthGraphQLClient Lcom/linkedin/android/onboarding/graphql/OnboardingGraphQLClient;,m(field:Lcom/linkedin/android/growth/onboarding/OnboardingDashRepositoryImpl;->growthGraphQLClient Lcom/linkedin/android/onboarding/graphql/OnboardingGraphQLClient;,voyagerOnboardingDashOnboardingStep.e6c1d03efb8d6` | Unknown |
| `learningPathUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository;->groupsGraphQLClient Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;,m(field:Lcom/linkedin/android/groups/dash/pinpost/GroupsPinPostRepository;->groupsGraphQLClient Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;,voyagerGroupsDashGroupPostPinsV2.0255ce7292f5e3983a838bebe3e06411,Group` | Unknown |

Central routes: `DASH_JOB_OPEN_TO_HIRING_SHOW_CASE`, `MEMBER_EMAIL_ADDRESS`, `PROFILE_DASH`, `PROFILE_DASH_EMPLOYMENT_TYPES`, `PROFILE_ENDORSEMENTS`.
Persisted queries: `voyagerDashGeo.781f6336e2ae2c63b5c4e4d4adac54f9`, `voyagerGroupsDashGroupPostPinsV2.0255ce7292f5e3983a838bebe3e06411`, `voyagerIdentityDashOpenToCards.b8559d680dac2d9072eb39020d28c983`, `voyagerIdentityDashProfileCards.97261cde2902cd975ba91ae52bfc3127`, `voyagerIdentityDashProfiles.c373419325b0571f409fac35a93e7353`, `voyagerLearningDashLearningPaths.ded3c3756e9a7690e62197cddcb8ce6c`, `voyagerMessagingDashCredits.5b198f2bc2ac0933bc794c1dc3f85f0c`, `voyagerMessagingDashMessengerThirdPartyMedia.6edd842789cd09c1382ed0466621628b`, `voyagerMessagingDashSecondaryInbox.94929c7049f97e84ae71cde84b1dd048`, `voyagerMessagingDashVirtualMeetingProvider.d7ed9cacc018c56e11ef4bc660e655be`, `voyagerNewsDashStorylines.685a6a4399c94330004baae62dfdf893`, `voyagerOnboardingDashOnboardingStep.e6c1d03efb8d6e27afdb3e84a73326b2`, `voyagerOrganizationDashLeadAnalytics.a77cf317d588721877817a30ba05ba68`, `voyagerPremiumDashAssessments.072df865d807477f338ae2c17976d837`, `voyagerPremiumDashInterviewPrepWelcomeModal.c7d09a987d6f0249061114e834423df3`, `voyagerPremiumDashPremiumPageHeaders.62b029b8ce30a19e3ee619c9ebaaa500`.
Response fields: `dashGeoByCurrentIp`, `doSubmitFormAndFetchNextStepOnboardingDashOnboardingStep`, `groupsDashGroupPostPinsV2ByGroup`, `identityDashOpenToCardsByDetails`, `identityDashProfileCardsByProfileGuidance`, `identityDashProfilesByMemberIdentity`, `learningDashLearningPathsById`, `messagingDashCredits`, `messagingDashSecondaryInboxByPreviewBanner`, `messagingDashVirtualMeetingProviderAll`, `messengerThirdPartyMediaByGifSearch`, `newsDashStorylinesByTopStories`, `organizationDashLeadAnalyticsByOrganization`, `premiumDashAssessmentsAll`, `premiumDashInterviewPrepWelcomeModal`, `premiumDashPremiumPageHeadersBySmallBusinessTrendingContent`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contacts/MemberEmailAddress;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPostPinInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/EmploymentType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/EndorsedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/opento/OpenToCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningPath;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/Credits;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/SecondaryInboxPreviewBanner;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Storyline;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStep;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/LeadAnalytics;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumPageHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/Assessment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/InterviewPrepWelcomeModal;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/ExternalMedia;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/pymk/PeopleYouMayKnow;`. See the model inventory for field types.

<a id="44e24fedac484159"></a>

## onRefresh

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/learning/LearningReviewDetailsFeature$1;->onRefresh()Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/learning/LearningReviewDetailsFeature$1;`, `Lcom/linkedin/android/learning/LearningReviewDetailsFeature;`. See the model inventory for field types.

<a id="dc586f02408ca47d"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/WatchpadInitializationRequestData;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;I)V
```


<a id="47e3e879ebcfca1d"></a>

## copy$default

DEX: `classes4.dex`. Return: `com.linkedin.android.learning.WatchpadInitializationRequestData`.

```text
Lcom/linkedin/android/learning/WatchpadInitializationRequestData;->copy$default(Lcom/linkedin/android/learning/WatchpadInitializationRequestData;Lcom/linkedin/android/pegasus/gen/common/Urn;I)Lcom/linkedin/android/learning/WatchpadInitializationRequestData;
```

Model declarations: `Lcom/linkedin/android/learning/WatchpadInitializationRequestData;`. See the model inventory for field types.

<a id="a3d30d96f8fde541"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/graphql/LearningGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerLearningDashLearningCourses.1b96d1945f24bbf0a53738b492553e8a`, `voyagerLearningDashLearningCourses.71cecb3efc09c445fe9ce06a5448e37a`, `voyagerLearningDashLearningCourses.ef3390af72a4d0c29c1a01b47693f64f`, `voyagerLearningDashLearningPaths.ded3c3756e9a7690e62197cddcb8ce6c`, `voyagerLearningDashLearningVideoPlayMetadata.60153580acb0fb61640120ff01a543e1`, `voyagerLearningDashLearningVideoPlayMetadata.9e5c3560d49a8e7dabb4e720ea2cc2e0`, `voyagerLearningDashLearningVideos.2c68732b9844591a6d00e2d68ea2737e`, `voyagerLearningDashReviews.a78911f5ed272b00cea30a2313d58d8c`.

<a id="3b50e19b22da85fc"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/graphql/LearningGraphQLClient;-><init>()V
```


<a id="f43d4b7b3842e443"></a>

## learningReviewsByFindByCourse

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/learning/graphql/LearningGraphQLClient;->learningReviewsByFindByCourse(Ljava/lang/String;Ljava/lang/Integer;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/ratingAndReviews/ReviewFilterType;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `learningCourseUrn` | `parameter:arg0` | Unknown |
| `count` | `parameter:arg1` | Unknown |
| `learningReviewSortOrder` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/ratingAndReviews/LearningReviewsSortOrder;->MOST_UPVOTED Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/ratingAndReviews/LearningReviewsSortOrder;` | Unknown |
| `reviewFilterType` | `register:v5` | Unknown |
| `start` | `register:v6` | Unknown |

Persisted queries: `voyagerLearningDashReviews.a78911f5ed272b00cea30a2313d58d8c`.
Response fields: `learningDashReviewsByFindByCourse`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/ratingAndReviews/LearningReview;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/ratingAndReviews/LearningReviewsSortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/ratingAndReviews/ReviewMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="1e7ce7f7c8cebb1b"></a>

## learningVideoPlayMetadataByVideo

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/learning/graphql/LearningGraphQLClient;->learningVideoPlayMetadataByVideo(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `videoUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerLearningDashLearningVideoPlayMetadata.60153580acb0fb61640120ff01a543e1`.
Response fields: `learningDashLearningVideoPlayMetadataByVideo`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideoPlayMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="a94a814fe9763c49"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesTransformer;Ljava/lang/String;Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesRepository;Lcom/linkedin/android/forms/FormsSavedState;Lcom/linkedin/android/careers/jobdetail/JobDetailSectionPreferenceHubRefreshSignaler;Lcom/linkedin/android/profile/components/ProfileRefreshSignaler;)V
```


<a id="d3ba5ef864ddc9ef"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesPresenter$$ExternalSyntheticLambda0;->onClick(Landroid/content/DialogInterface;I)V
```


<a id="200cdfc41ed4e9dd"></a>

## access$triggerSaveInternalPreferences

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesPresenter;->access$triggerSaveInternalPreferences(Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesPresenter;Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesViewData;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `formElementInputs` | `toFormElementInputForInputList(register:v11)` | Unknown |

Persisted queries: `voyagerJobsDashInternalMobilityPreference.458c21adeb552d7fa205abf5a6434f71`.
Response fields: `doSaveAndConfirmJobsDashInternalMobilityPreference`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToNextActionsView;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="f75de4276d578bd7"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesRepository$deleteInternalPreferences$1;-><init>(Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="09420162ad11f923"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesRepository$deleteInternalPreferences$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerJobsDashInternalMobilityPreference.5bae5bd18f37b20160930c1be0a59395`, `voyagerJobsDashInternalMobilityPreference.f0e2c77dc9c9586276663cfe3b65fc3f`.
Response fields: `deleteJobsDashInternalMobilityPreference`, `jobsDashInternalMobilityPreference`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/InternalMobilityPreferenceFormPage;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="0b63b2eabed34461"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/jobpreferences/internalpreferences/OpenToInternalPreferencesDetailsFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/learning/jobpreferences/internalpreferences/OpenToInternalPreferencesTransformer;Lcom/linkedin/android/learning/jobpreferences/internalpreferences/OpenToInternalPreferencesRepository;)V
```


<a id="366a55f897bd2684"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="3a0cb42265dde35d"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/learning/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="fee8d191ac1688d7"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/learning/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="044f51df7d966fa7"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="dcc7786a48e63f85"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/learning/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="81758dc163ba2b84"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/watchpad/LearningWatchpadVideoInitializationFeature;-><init>(Landroid/os/Bundle;Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Lcom/linkedin/android/feed/framework/update/UpdateTransformer$Factory;Lcom/linkedin/android/learning/watchpad/LearningUpdateTransformer;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/rumclient/RumSessionProvider;Lkotlin/coroutines/CoroutineContext;Lcom/linkedin/android/learning/LearningRepository;)V
```


<a id="8e01d8b91ca1b141"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/learning/watchpad/WatchpadCourseCheckoutObserverImpl;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourseCheckoutInformation;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/payments/purchase/destRedirectUrl`.
