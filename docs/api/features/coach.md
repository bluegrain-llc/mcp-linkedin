# coach: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#a9d4e37876a25a8d) | arg0: com.linkedin.android.messaging.realtime.RealTimeHelper, arg1: com.linkedin.android.infra.shared.MemberUtil, arg2: kotlin.coroutines.CoroutineContext |  |
| [subscribeToCoachBroadcastStreamingTopic](#9b212dc5dbe2dda7) |  |  |
| [accept](#6387fa1971bb81aa) | arg0: java.lang.Object |  |
| [apply](#1e131216e997dcaf) | arg0: java.lang.Object |  |
| [apply](#87e416c5929bbdd1) | arg0: java.lang.Object |  |
| [onLoadWithArgument](#32b132bc8be24676) | arg0: java.lang.Object |  |
| [sendCancelAPI](#ad6577bdfffc5489) | arg0: java.lang.String, arg1: boolean | voyagerCoachDashPrompt.4e9bf9bb1fc991c31c273825a9f7e9a3 |
| [sendMessage](#32de5d849672ff7c) | arg0: java.lang.String, arg1: java.lang.String, arg2: boolean, arg3: boolean |  |
| [onChanged](#c3f6f62f436bc974) | arg0: java.lang.Object |  |
| [onClick](#8a46fe532e77b037) | arg0: android.view.View |  |
| [onTouch](#1764d9ca0b92341e) | arg0: android.view.View, arg1: android.view.MotionEvent |  |
| [handleOnBackPressed](#842611ba12751aa5) |  |  |
| [onClick](#abd0cfd1b2aa69d0) | arg0: android.view.View |  |
| [onViewCreated](#950730ade206be06) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onResponse](#a68e8be913901f74) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<init>](#ff560267d5f705ae) | arg0: com.linkedin.android.LibraRepositoryImpl, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.libra.LibraProduct, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.libra.filter.LibraFilterQuery, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.lang.String, arg6: com.linkedin.android.infra.data.FlagshipDataManager, arg7: java.lang.String |  |
| [<init>](#35d75888f60b6582) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.Object, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: int |  |
| [<init>](#44088eadcac37e3d) | arg0: com.linkedin.android.conversations.socialdetail.SocialDetailRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#416ce554fd5388ca) | arg0: com.linkedin.android.groups.dash.membership.GroupsMembershipRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.GroupMembershipActionType, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#1a8a25a1b8131f35) | arg0: com.linkedin.android.groups.dash.membership.GroupsMembershipRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: java.lang.String, arg6: java.lang.Long, arg7: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#2d6ceea2e6b30ebb) | arg0: com.linkedin.android.growth.launchpad.LaunchpadRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.util.ArrayList, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.LaunchpadContext, arg7: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#f959ae987fd8e887) | arg0: com.linkedin.android.guide.GuideMessageV2RepositoryImpl, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.guide.GuideQueryContextForInput, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#eda6ed66264a8c66) | arg0: com.linkedin.android.media.framework.repository.ContentGroupRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.util.LinkedHashMap, arg4: com.linkedin.android.infra.data.FlagshipDataManager$$ExternalSyntheticLambda1, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#f3a60887b6612cb5) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentCollectionsContentType, arg1: com.linkedin.android.creator.profile.CreatorProfileRepository, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String, arg4: java.lang.Integer, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.infra.data.FlagshipDataManager, arg7: java.lang.String |  |
| [<init>](#307f685336ccada8) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.events.EventsRepositoryImpl, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.events.ProfessionalEvent, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.infra.data.FlagshipDataManager, arg7: java.lang.String |  |
| [<init>](#6e75e668e2fc5892) | arg0: com.linkedin.android.premium.analytics.card.AnalyticsCardRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.DimensionType, arg5: com.linkedin.android.search.filters.SearchFiltersMap, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.premium.analytics.SurfaceType |  |
| [<init>](#a26964726c788b49) | arg0: com.linkedin.android.premium.uam.redeem.AtlasRedeemRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.RedeemType, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.TrackingContextForInput, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#5f9ebbc9c5cf83c1) | arg0: com.linkedin.android.profile.components.VerificationsComponentRepositoryImpl, arg1: java.lang.String, arg2: java.lang.String, arg3: java.util.List, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.InlineVerificationUseCase, arg6: com.linkedin.android.infra.data.FlagshipDataManager, arg7: java.lang.String |  |
| [<init>](#d10b66bb3f829ae3) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.ProfileNextBestActionPageType, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.ProfileEntityUnionForWrite, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.PreviousPageActionForInput, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.ProfileNextBestActionPageType, arg7: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#5dce626ded4068db) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.util.ArrayList, arg3: com.linkedin.gen.avro2pegasus.events.common.identity.ProfileFormEntryPoint, arg4: java.util.ArrayList, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: java.lang.String |  |
| [<init>](#900c05097c0b8458) | arg0: java.lang.String, arg1: com.linkedin.android.conversations.comments.CommentsRepositoryImpl, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg7: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#33f1b4d3efab6b62) | arg0: java.lang.String, arg1: org.json.JSONObject, arg2: com.linkedin.android.hiring.promote.JobPromoteRepository, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#124dfa1593750d9e) | arg0: kotlin.reflect.KFunction, arg1: com.linkedin.android.notifications.push.NotificationsPushRegistrationRepository, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#51426ec997607b1a) |  | GROUPS_DASH_MEMBERSHIPS, MULTI_PHOTO_CREATE, PROFESSIONAL_EVENTS_DASH, voyagerFeedDashFrameworksMiniUpdates.f7d20b270d7659e6de0d00b2ba0ec168, voyagerGroupsDashGroupMemberships.ebc5bcbf5bdd51197e0360183bf8a36d, voyagerGuideDashMessage.ab33d8e620afb2dbff62e31a4b426c8f, voyagerIdentityDashInlineVerification.7e9c482039300305030f889ceaa3f187, voyagerIdentityDashProfileEditFormPages.c10b00ac26661749070fcc9988e5ed70, voyagerLaunchpadDashLaunchpadViews.90072573708067dfc439c638bdbc8464, voyagerPremiumDashAnalyticsCard.dedbcbc73e27d72d3147750223f1f527, voyagerPremiumDashLibraView.3aa2f450f1a537754188063ed5b7fd7e, voyagerPremiumDashPremiumRedeemFlow.61f8759bdc1a357e1977c7d78c883368, voyagerSocialDashComments.8ada653d14b465e4f86d3ed7dcbe6695, voyagerSocialDashSocialDetails.6b4ee218679061ff5d169ac1d7c3d0fb, voyagerTalentbrandDashTargetedContents.4df8fd8135c25086962d03eb11789f9d |
| [<init>](#57bb24b82223bddf) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.Object, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [<init>](#7b81c9213ba7dcf7) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: java.lang.Object, arg2: java.lang.String, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: int |  |
| [<init>](#2f1c9297e1bdbf40) | arg0: com.linkedin.android.assessments.skillsdemonstration.SkillsDemonstrationRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#2d3ff7792570ab40) | arg0: com.linkedin.android.careers.company.CompanyRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#ebc5506810c0850e) | arg0: com.linkedin.android.careers.company.CompanyRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#0f29649b635dfd5e) | arg0: com.linkedin.android.careers.jobdetail.JobConnectionsListRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#658a81fa63cea332) | arg0: com.linkedin.android.careers.jobpreferences.JobPreferencesRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobSeekingPreferencesViewType, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#8a6ff7a113b1fcbc) | arg0: com.linkedin.android.careers.jobsearch.home.JobSearchHomeStartersRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobsMatchingOrigin, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#330124d1ebc4627b) | arg0: com.linkedin.android.careers.jobsearch.jserp.JserpRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.search.ContinuousDiscoveryQueryForInput, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d8b5512ccc587c3a) | arg0: com.linkedin.android.careers.opentojobs.OpenToJobsRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.OpenToWorkPreferencesType, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9fce8a49fb055269) | arg0: com.linkedin.android.careers.opentojobs.OpenToJobsRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9785fc179dab585b) | arg0: com.linkedin.android.careers.opentojobs.OpenToJobsRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9f17af3052783cc1) | arg0: com.linkedin.android.careers.opentojobs.OpenToJobsRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.ArrayList, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#b8d4615243080153) | arg0: com.linkedin.android.careers.recentsearches.JobAlertRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d8dd7bd3b3fe3cf4) | arg0: com.linkedin.android.creator.experience.creatormode.CreatorModeFormRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#c21e6b15f7a1e567) | arg0: com.linkedin.android.creator.experience.dashboard.CreatorDashboardRepository, arg1: java.util.ArrayList, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#688b315fe5943b00) | arg0: com.linkedin.android.creator.experience.growth.JobseekerRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#4361d8f1de9954ac) | arg0: com.linkedin.android.datamanager.DataManager, arg1: org.json.JSONObject, arg2: androidx.collection.ArrayMap, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#0dce6780c40c3afe) | arg0: com.linkedin.android.events.EventAttendeesRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.SearchQueryForInput, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#471ef445e8523dff) | arg0: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#24c499c75424d6fb) | arg0: com.linkedin.android.feed.pages.celebrations.OccasionRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#fc56bc6a0cc52447) | arg0: com.linkedin.android.feed.pages.controlmenu.UpdateControlMenuRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#5cfdca8e3b9305ba) | arg0: com.linkedin.android.groups.dash.entity.GroupsDashRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#c3518acfe47a9e5a) | arg0: com.linkedin.android.groups.dash.membership.GroupsMembershipRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#21713d05f4d03425) | arg0: com.linkedin.android.groups.dash.membership.GroupsMembershipRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.GroupAdminSettingsForUpdateWithId, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d681db57e8c2ce6e) | arg0: com.linkedin.android.growth.onboarding.IntentDashRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.onboarding.goal.Goal, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#26a95aecc79569ee) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.careers.OrganizationInterestRepository, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.sponsoredcontent.leadgen.LeadGenForm, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#39e412b7c2ffa4ba) | arg0: java.lang.String, arg1: com.linkedin.android.events.EventsCardGroupRepositoryImpl, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#7cebc0213934b4d7) |  | FEED_DASH_LEAD_GEN_FORM, GOALS_DASH, JOB_RELEVANCE_FEEDBACK_DASH, OPEN_TO_WORK_FORM_ELEMENT_INPUT, voyagerCoachDashHistory.dc70f7766d12ce299dfc5185b1791ddd, voyagerCoachDashOnboarding.0ef95407feac5328254d1171d0e3bf0f, voyagerConsentexperienceDashAdConsentInfoView.5179d8c9d155a51a654d9d89a421d99d, voyagerContentcreationDashUpdateUrlPreview.8c3e8b48124253235c21f9edfcae557f, voyagerEventsDashEventsCardGroupResource.3d383ae89b20ca70e2d2be812ca807f9, voyagerFeedDashCreatorExperienceDashboard.f6eb316247e29d053f95b7bbcf824887, voyagerFeedDashOccasions.32a5bb34a46dcdc33497167f9a0430e6, voyagerFeedDashSponsoredUpdates.2473d31bee24c35806f3d5406e6541d3, voyagerFeedDashUpdateActions.c9574c080d218a23f81b0d0834fd1883, voyagerGroupsDashGroupAdminSettings.4df6d7054e056304e40a552864a9fbed, voyagerGroupsDashGroupAdminSettings.8a7c5490658cb3b99194b10e28d1b6d5, voyagerJobsDashAssessmentsTalentAssessmentsSettings.4c298e2b5e6fcff2574d3520826a0942, voyagerJobsDashJobAlerts.c72b92f7e0b88a876763ed8716a6be35, voyagerJobsDashJobPostingConnectionDetails.d80c2bad195437844120c4bed164aa38, voyagerJobsDashJobSeekingPreferencesView.ba43f6674e0e7c0958e61ca09ac817c1, voyagerJobsDashJobsFeed.ac6cefb5d1ba73942604e54de43eafd0, voyagerJobsDashOpenToWorkPreferencesView.12e9f5e248480be06d86f9307f2b99c1, voyagerJobsDashOpenToWorkSegmentPreferences.b11fc2db40fd9f8057a96c6cad54f8cc, voyagerJobsTalentBrandDashOrganizationJobs.a8e6b0bf95e66fbf620c9c65b4e9e8ab, voyagerSearchDashClusters.75dbd5da79fac1fdb90d4a49fdbb14c9, voyagerTalentbrandDashTargetedContents.506d5796ad6e497a408ec57be172938a |
| [<init>](#19c91bad1bc4dc6c) | arg0: com.linkedin.android.careers.OrganizationInterestRepository, arg1: java.lang.String, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#7364c53b90e20d4e) | arg0: com.linkedin.android.careers.company.CompanyRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#c07437f311039b1e) | arg0: com.linkedin.android.careers.jobalert.JobAlertCreatorRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String |  |
| [<init>](#5f5a968a6ff42a61) | arg0: com.linkedin.android.careers.jobalert.JobAlertCreatorRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.search.JobSearchQuery, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9d2b808e26557aa4) | arg0: com.linkedin.android.careers.jobalert.JobAlertCreatorRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#e3e694aeaf98e2a8) | arg0: com.linkedin.android.careers.jobalert.JobAlertCreatorRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: java.util.ArrayList, arg4: java.util.ArrayList, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#e9f0eb09644f3df0) | arg0: com.linkedin.android.careers.jobpreferences.PayPreferencesRepository, arg1: java.util.ArrayList, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.PayPreferenceFormOrigin, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#c2b7b7b452427fe9) | arg0: com.linkedin.android.careers.jobsearch.jserp.JserpRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.search.JobSearchQuery, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.guide.GuidePromptFetcherRepository$$ExternalSyntheticLambda0 |  |
| [<init>](#6025270b9c204052) | arg0: com.linkedin.android.careers.opentojobs.OpenToJobsRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: android.net.Uri, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#50b590ffbdce6c4f) | arg0: com.linkedin.android.careers.opentojobs.OpenToJobsRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.OpenToWorkPreferencesType, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#799b76eadddf2978) | arg0: com.linkedin.android.careers.opentojobs.OpenToJobsRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadType, arg4: java.util.List, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#ae7bb90f312c2b3c) | arg0: com.linkedin.android.coach.CoachChatRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.coach.CoachQueryContextV2ForInput, arg4: java.lang.String |  |
| [<init>](#4ddd5781564a4845) | arg0: com.linkedin.android.contentexperience.ConsentInfoViewRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#9c7ffa54aa11be58) | arg0: com.linkedin.android.conversations.comments.CommentActionsDashRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#f66ccbe5cf8de99b) | arg0: com.linkedin.android.conversations.comments.CommentActionsDashRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.util.HashSet |  |
| [<init>](#75f62b8ecbb8b44e) | arg0: com.linkedin.android.conversations.comments.GraphQLCommentActionsRepositoryImpl, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.NormCommentForUpdateWithId, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#3e9b4f4152cf8fe7) | arg0: com.linkedin.android.conversations.comments.GraphQLPendingCommentsRepositoryImpl, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.NormComment, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.util.Set, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#4cf7bc9a51069497) | arg0: com.linkedin.android.conversations.votesdetail.PollSummaryRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#77daa46e30f1bfc3) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: org.json.JSONObject, arg3: java.util.Map, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#f76dd6995ce0b81d) | arg0: com.linkedin.android.feed.pages.translationsettings.TranslationSettingsRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#882a4bcb86de227c) | arg0: com.linkedin.android.groups.dash.entity.GroupsDashRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#ec38fdf2f5b2b6d1) | arg0: com.linkedin.android.groups.dash.entity.GroupsDashRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.Group, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#e4c96eb67b0e156e) | arg0: com.linkedin.android.groups.dash.entity.GroupsPromotionsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.groups.GroupPromotionUseCase, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#40e8334f11d1d169) | arg0: com.linkedin.android.groups.dash.membership.GroupsMembershipRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: org.json.JSONObject, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#02ba1ec812a8848c) | arg0: com.linkedin.android.growth.onboarding.OnboardingDashRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#fd7c7b5afc75bf57) | arg0: com.linkedin.android.growth.onboarding.OnboardingDashRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.onboarding.OnboardingUserAction, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.onboarding.OnboardingStepType, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#2e5064809a6326f6) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.talentbrand.CandidateInterestMember, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.careers.OrganizationInterestRepository, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#83c5f6129a3fb177) | arg0: java.lang.String, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.events.EventsRepositoryImpl, arg3: java.lang.String, arg4: java.util.Set, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#c775d4d74f269e5c) | arg0: java.lang.String, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: int |  |
| [getDataManagerRequest](#76679f621c95ff21) |  | CANDIDATE_INTEREST_MEMBER, FEED_SOCIAL_DASH_NORM_COMMENTS, GROUPS_DASH_MEMBERSHIPS, JOBS_JOB_ALERTS, JOB_POSTINGS, ONBOARDING_STEP_DASH, voyagerCoachDashHistory.618886f0c3360a1e04b5459071e959a5, voyagerConsentexperienceDashAdConsentInfoView.8d3e29332be6ba583c79249d5db2b4c3, voyagerFeedDashDynamicTranslations.d92db237590abf182ae5828483a91878, voyagerGroupsDashGroupPromotions.a13ac421fe9489156dfa0eefc9ee0a32, voyagerJobsDashMinimumPay.cf335d805def21cf9e67f8c7c0454076, voyagerJobsDashOpenToWorkPreferencesForm.a9cc0dac2efc5b5b07b718d317f0f7c5, voyagerJobsDashOpenToWorkSuggestionViewModels.6b4b4e58088b9cf2e378412413b5ce3f, voyagerSocialDashNormComments.cd3d2a3fd6c9b2881c7cac32847ec05e, voyagerSocialDashNormComments.e5d241e394f629991b5784eb2b358e59, voyagerTalentbrandDashCandidateInterestMember.79f1b7460ee955fd9c6d6f61985ad72b, voyagerTalentbrandDashTargetedContents.eee1de119d688cd4cd5c4dcae7b2c825 |
| [onChanged](#c99ec77e631cc1e2) | arg0: java.lang.Object |  |
| [m](#a6cc3ca87847ff17) | arg0: com.linkedin.android.feed.framework.graphql.FeedFrameworkGraphQLClient, arg1: java.lang.String, arg2: java.lang.String |  |
| [m](#15b863ad1715c01e) | arg0: com.linkedin.android.groups.graphql.GroupsGraphQLClient, arg1: java.lang.String, arg2: java.lang.String |  |
| [onActionCompleted](#1bbbcd835ab325de) | arg0: com.linkedin.android.careers.shared.CachedAttributedText |  |
| [getDataManagerRequest](#ba751c431237a0b0) |  | DASH_JOB_APPLICATIONS |
| [getRequestForPage](#b3771577feb2fd0b) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | CONTENT_CREATION_DASH_CONTAINERS, HIRING_INVITE_HIRING_PARTNERS, PROFILE_DASH |
| [onChanged](#6aaa20312923b9b8) | arg0: java.lang.Object | MARKETPLACES_SERVICE_QUESTIONNAIRE |
| [run](#8884bf05b457dc19) |  |  |
| [onChanged$com$linkedin$android$events$detour$EventsDetourManagerLegacy$$ExternalSyntheticLambda2](#599edbdbfd55fe3e) | arg0: java.lang.Object |  |
| [onChanged](#605414da48a22c82) | arg0: java.lang.Object |  |
| [onViewCreated](#12d9c470b182e477) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [attachViewData](#0ef9c92655b0f928) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |

<a id="a9d4e37876a25a8d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachBroadcastStreamingRepository;-><init>(Lcom/linkedin/android/messaging/realtime/RealTimeHelper;Lcom/linkedin/android/infra/shared/MemberUtil;Lkotlin/coroutines/CoroutineContext;)V
```

Response fields: `doDecorateCoachGaiResponseCoachDashGaiRealtimeDecoration`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="9b212dc5dbe2dda7"></a>

## subscribeToCoachBroadcastStreamingTopic

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachBroadcastStreamingRepository;->subscribeToCoachBroadcastStreamingTopic()V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/GraphQLQueryParams$Builder;`. See the model inventory for field types.

<a id="6387fa1971bb81aa"></a>

## accept

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatFeature$$ExternalSyntheticLambda10;->accept(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/messaging/compose/ComposeSelectedRecipient$SelectedProfile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachHistoryEntryUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachStreamingResponseHistoryWrapper;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/EntityInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPendingAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/attribute/Attribute;`. See the model inventory for field types.

<a id="1e131216e997dcaf"></a>

## apply

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/coach/CoachChatFeature$$ExternalSyntheticLambda11;->apply(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/LoadingMessage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/CoverPhotoItem$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/CoverPhotoItemBackground$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/CoverPhotoItemBackgroundForWrite$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PhotoFilterPicture$Builder;`, `Lcom/linkedin/android/profile/backgroundimage/upload/ProfileBackgroundImageUploadInfo;`. See the model inventory for field types.

<a id="87e416c5929bbdd1"></a>

## apply

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/coach/CoachChatFeature$$ExternalSyntheticLambda4;->apply(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoTheme;`. See the model inventory for field types.

<a id="32b132bc8be24676"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/coach/CoachChatFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/coach/CoachChatArguments;`, `Lcom/linkedin/android/conversations/conversationstarters/ConversationStartersArgument;`, `Lcom/linkedin/android/conversations/reactionsdetail/ReactionsDetailArgument;`, `Lcom/linkedin/android/conversations/updatedetail/UpdateArgument;`, `Lcom/linkedin/android/conversations/votesdetail/PollVoteArgument;`, `Lcom/linkedin/android/groups/dash/entity/GroupsUpdateMembershipArgument;`, `Lcom/linkedin/android/groups/dash/managemembers/GroupsDashManageMembersRequestArgument;`, `Lcom/linkedin/android/live/LiveViewerRecentCommentArgument;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/content/UpdateAttachment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/UpdateDetailEntryPoint$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/ReactionSortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="ad6577bdfffc5489"></a>

## sendCancelAPI

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatFeature;->sendCancelAPI(Ljava/lang/String;Z)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `interactionId` | `parameter:arg0` | Unknown |
| `sessionId` | `getSessionId(field:Lcom/linkedin/android/coach/CoachChatFeature;->coachRealtimeManager Lcom/linkedin/android/coach/CoachRealtimeManager;)` | Unknown |
| `queryContextV2` | `register:v1` | Unknown |

Persisted queries: `voyagerCoachDashPrompt.4e9bf9bb1fc991c31c273825a9f7e9a3`.
Response fields: `doCancelCoachDashPrompt`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="32de5d849672ff7c"></a>

## sendMessage

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/coach/CoachChatFeature;->sendMessage(Ljava/lang/String;Ljava/lang/String;ZZ)Ljava/lang/String;
```

Response fields: `doDecorateCoachGaiResponseCoachDashGaiRealtimeDecoration`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachQueryContextV2ForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachQueryContextV2ForInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/realtime/api/RealTimeUrnFactory;`. See the model inventory for field types.

<a id="c3f6f62f436bc974"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatFragment$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1655947`.

<a id="8a46fe532e77b037"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatFragment$$ExternalSyntheticLambda2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pages/orgpage/actions/PagesSuggestedPageActionDismissActionData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/navigation/OrganizationalPageMenuItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/navigation/OrganizationalPageMenuItemType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.

<a id="1764d9ca0b92341e"></a>

## onTouch

DEX: `classes5.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/coach/CoachChatFragment$$ExternalSyntheticLambda3;->onTouch(Landroid/view/View;Landroid/view/MotionEvent;)Z
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.slideshare.net/slideshow/embed_code/null`.

<a id="842611ba12751aa5"></a>

## handleOnBackPressed

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatFragment$1;->handleOnBackPressed()V
```

Model declarations: `Lcom/linkedin/android/hiring/promote/JobPromotionPricingTierBaseFeature;`. See the model inventory for field types.

<a id="abd0cfd1b2aa69d0"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatFragment$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/careers/jobshome/feed/JobsPremiumUpsellBottomSheetViewData;`, `Lcom/linkedin/android/conversations/updatedetail/UpdateDetailFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/jobs/application-settings?hideTitle=true`, `/mypreferences/m/categories/communications`, `https://www.linkedin.com/pulse/topics/home/`.

<a id="950730ade206be06"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachOnboardingWidgetType;`. See the model inventory for field types.

<a id="a68e8be913901f74"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/feed/framework/update/UpdateCollapseViewData$ActionSurveyConfirmationCollapseViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareMediaCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareMediaForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/HidePostAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OrganizationMemberVerification;`, `Lcom/linkedin/android/pegasus/gen/batch/BatchGet;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/FollowingInfo;`, `Lcom/linkedin/android/pegasus/gen/voyager/contentcreation/shared/MediaAssetStatus;`. See the model inventory for field types.

<a id="ff560267d5f705ae"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/LibraRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/LibraProduct;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/filter/LibraFilterQuery;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="35d75888f60b6582"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="44088eadcac37e3d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="416ce554fd5388ca"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="1a8a25a1b8131f35"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/Long;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="2d6ceea2e6b30ebb"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/growth/launchpad/LaunchpadRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/util/ArrayList;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadContext;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f959ae987fd8e887"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/guide/GuideMessageV2RepositoryImpl;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideQueryContextForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="eda6ed66264a8c66"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/media/framework/repository/ContentGroupRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/LinkedHashMap;Lcom/linkedin/android/infra/data/FlagshipDataManager$$ExternalSyntheticLambda1;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f3a60887b6612cb5"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;Lcom/linkedin/android/creator/profile/CreatorProfileRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/Integer;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="307f685336ccada8"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/events/EventsRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="6e75e668e2fc5892"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/premium/analytics/card/AnalyticsCardRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/DimensionType;Lcom/linkedin/android/search/filters/SearchFiltersMap;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/premium/analytics/SurfaceType;)V
```


<a id="a26964726c788b49"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/RedeemType;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/TrackingContextForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="5f9ebbc9c5cf83c1"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/profile/components/VerificationsComponentRepositoryImpl;Ljava/lang/String;Ljava/lang/String;Ljava/util/List;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerificationUseCase;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="d10b66bb3f829ae3"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileNextBestActionPageType;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEntityUnionForWrite;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/PreviousPageActionForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileNextBestActionPageType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="5dce626ded4068db"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/util/ArrayList;Lcom/linkedin/gen/avro2pegasus/events/common/identity/ProfileFormEntryPoint;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="900c05097c0b8458"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="33f1b4d3efab6b62"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/hiring/promote/JobPromoteRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="124dfa1593750d9e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;-><init>(Lkotlin/reflect/KFunction;Lcom/linkedin/android/notifications/push/NotificationsPushRegistrationRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="51426ec997607b1a"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileFormEntryPoint` | `register:v2` | Unknown |
| `originEntityUrns` | `register:v14` | Unknown |
| `challengeId` | `register:v7` | Unknown |
| `emailAddress` | `register:v6` | Unknown |
| `companyUrn` | `register:v15` | Unknown |
| `useCase` | `register:v13` | Unknown |
| `encryptedData` | `register:v7` | Unknown |
| `redeemType` | `register:v15` | Unknown |
| `planType` | `register:v6` | Unknown |
| `trackingContext` | `register:v14` | Unknown |
| `edgeInsightsAnalyticsCardUrn` | `toString(register:v7)` | Unknown |
| `dimensionType` | `register:v6` | Unknown |
| `sessionId` | `register:v6` | Unknown |
| `interactionId` | `register:v15` | Unknown |
| `queryContext` | `register:v13` | Unknown |
| `currentCardType` | `5` | Unknown |
| `currentCtaType` | `register:v15` | Unknown |
| `launchpadContext` | `register:v14` | Unknown |
| `vieweeUrn` | `toString(register:v14)` | Unknown |
| `moduleKey` | `register:v7` | Unknown |
| `id` | `register:v1` | Unknown |
| `nonMemberActorUrn` | `register:v2` | Unknown |
| `sortOrder` | `register:v15` | Unknown |
| `commentUrn` | `register:v1` | Unknown |
| `cursor` | `register:v7` | Unknown |
| `organizationActorUrn` | `register:v3` | Unknown |
| `functionUrn` | `register:v7` | Unknown |
| `memberHandleUrn` | `register:v6` | Unknown |
| `targetedContentUrn` | `register:v15` | Unknown |
| `phoneNumber` | `register:v14` | Unknown |
| `product` | `register:v14` | Unknown |
| `targetEntityUrn` | `register:v7` | Unknown |

Central routes: `GROUPS_DASH_MEMBERSHIPS`, `MULTI_PHOTO_CREATE`, `PROFESSIONAL_EVENTS_DASH`.
Persisted queries: `voyagerFeedDashFrameworksMiniUpdates.f7d20b270d7659e6de0d00b2ba0ec168`, `voyagerGroupsDashGroupMemberships.ebc5bcbf5bdd51197e0360183bf8a36d`, `voyagerGuideDashMessage.ab33d8e620afb2dbff62e31a4b426c8f`, `voyagerIdentityDashInlineVerification.7e9c482039300305030f889ceaa3f187`, `voyagerIdentityDashProfileEditFormPages.c10b00ac26661749070fcc9988e5ed70`, `voyagerLaunchpadDashLaunchpadViews.90072573708067dfc439c638bdbc8464`, `voyagerPremiumDashAnalyticsCard.dedbcbc73e27d72d3147750223f1f527`, `voyagerPremiumDashLibraView.3aa2f450f1a537754188063ed5b7fd7e`, `voyagerPremiumDashPremiumRedeemFlow.61f8759bdc1a357e1977c7d78c883368`, `voyagerSocialDashComments.8ada653d14b465e4f86d3ed7dcbe6695`, `voyagerSocialDashSocialDetails.6b4ee218679061ff5d169ac1d7c3d0fb`, `voyagerTalentbrandDashTargetedContents.4df8fd8135c25086962d03eb11789f9d`.
Response fields: `doContactCompanyTalentbrandDashTargetedContents`, `doMessageV2GuideDashMessage`, `doSaveWithOriginEntityUrnsIdentityDashProfileEditFormPages`, `doSubmitThenRedirectLaunchpadDashLaunchpadViews`, `doUpdateMembershipGroupsDashGroupMemberships`, `doValidateChallengeAndVerifyIdentityDashInlineVerification`, `feedDashFrameworksMiniUpdatesByVieweeByFeedType`, `premiumDashAnalyticsCardById`, `premiumDashLibraViewByTargetEntity`, `premiumDashPremiumRedeemFlowByRedeemType`, `socialDashCommentsByRepliesByCursor`, `socialDashSocialDetailsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideMessageV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareMediaForCreate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerification;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPageSaveResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEntityUnionForWrite;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/RedirectAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/LibraView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/RedeemType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/redeem/PremiumRedeemFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MultiPhoto$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MultiPhotoBuilder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MultiPhotoEntity$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/NativeMediaSource;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/LongActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="57bb24b82223bddf"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="7b81c9213ba7dcf7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Ljava/lang/Object;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="2f1c9297e1bdbf40"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/assessments/skillsdemonstration/SkillsDemonstrationRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="2d3ff7792570ab40"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/company/CompanyRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="ebc5506810c0850e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/company/CompanyRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="0f29649b635dfd5e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/jobdetail/JobConnectionsListRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="658a81fa63cea332"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/jobpreferences/JobPreferencesRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobSeekingPreferencesViewType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="8a6ff7a113b1fcbc"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/jobsearch/home/JobSearchHomeStartersRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobsMatchingOrigin;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="330124d1ebc4627b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/jobsearch/jserp/JserpRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/ContinuousDiscoveryQueryForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d8b5512ccc587c3a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToWorkPreferencesType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9fce8a49fb055269"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9785fc179dab585b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9f17af3052783cc1"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="b8d4615243080153"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/careers/recentsearches/JobAlertRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d8dd7bd3b3fe3cf4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/creator/experience/creatormode/CreatorModeFormRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="c21e6b15f7a1e567"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/creator/experience/dashboard/CreatorDashboardRepository;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="688b315fe5943b00"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/creator/experience/growth/JobseekerRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="4361d8f1de9954ac"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Landroidx/collection/ArrayMap;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="0dce6780c40c3afe"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/events/EventAttendeesRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchQueryForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="471ef445e8523dff"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="24c499c75424d6fb"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/feed/pages/celebrations/OccasionRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="fc56bc6a0cc52447"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/feed/pages/controlmenu/UpdateControlMenuRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="5cfdca8e3b9305ba"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="c3518acfe47a9e5a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="21713d05f4d03425"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupAdminSettingsForUpdateWithId;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d681db57e8c2ce6e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/growth/onboarding/IntentDashRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/goal/Goal;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="26a95aecc79569ee"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/careers/OrganizationInterestRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="39e412b7c2ffa4ba"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;-><init>(Ljava/lang/String;Lcom/linkedin/android/events/EventsCardGroupRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="7cebc0213934b4d7"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `field:Lcom/linkedin/android/growth/onboarding/IntentDashRepositoryImpl;->pemTracker Lcom/linkedin/android/pem/PemTracker;` | Unknown |
| `groupAdminSettingsUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;->groupsGraphQLClient Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;,m(field:Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;->groupsGraphQLClient Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;,voyagerGroupsDashGroupAdminSettings.8a7c5490658cb3b` | Unknown |
| `updateActionsUrn` | `toString(register:v11)` | Unknown |
| `isCompanyActor` | `valueOf(register:v5)` | Unknown |
| `urn` | `toString(register:v11)` | Unknown |
| `viewContext` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SponsoredContentViewContext;->REVIEWER Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SponsoredContentViewContext;` | Unknown |
| `professionalEventUrn` | `toString(register:v11)` | Unknown |
| `query` | `field:Lcom/linkedin/android/events/EventsCardGroupRepositoryImpl;->pemTracker Lcom/linkedin/android/pem/PemTracker;` | Unknown |
| `count` | `valueOf(10)` | Unknown |
| `url` | `register:v11` | Unknown |
| `hashtags` | `register:v11` | Unknown |
| `consentUpdates` | `register:v10` | Unknown |
| `trackingId` | `register:v11` | Unknown |
| `onboardingWidgetType` | `generateRequestBuilder(register:v12,register:v0)` | Unknown |
| `jobAlertUrns` | `singleton(register:v3)` | Unknown |
| `formElementInputs` | `toFormElementInputForInputList(field:Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;->pemTracker Lcom/linkedin/android/pem/PemTracker;)` | Unknown |
| `profileUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,voyagerJobsDashOpenToWorkSegmentPreferences.b11fc2db40fd9f8057a96` | Unknown |
| `continuousDiscoveryQuery` | `generateRequestBuilder(field:Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,new:Lcom/linkedin/graphql/client/Query;.setQueryName(JobsOpenToWorkPreferencesViewByProfile))` | Unknown |
| `type` | `register:v11` | Unknown |
| `jobPostingUrn` | `toString(register:v11)` | Unknown |
| `companyUrn` | `toString(generateRequestBuilder(field:Lcom/linkedin/android/careers/jobdetail/JobConnectionsListRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/careers/jobdetail/JobConnectionsListRepository;->careersGraphQLClient Lcom/linkedin/andro)` | Unknown |
| `organizationTargetedContentUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/careers/company/CompanyRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/careers/company/CompanyRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,voyagerJobsTalentBrandDashOrganizationJobs.a8e6b0bf95e66fbf620c9c65b4e9e8ab,JobsTalen` | Unknown |
| `jobPostingEntityUrn` | `toString(register:v11)` | Unknown |
| `queryContextV2` | `field:Lcom/linkedin/android/assessments/skillsdemonstration/SkillsDemonstrationRepository;->pemTracker Lcom/linkedin/android/pem/PemTracker;` | Unknown |

Central routes: `FEED_DASH_LEAD_GEN_FORM`, `GOALS_DASH`, `JOB_RELEVANCE_FEEDBACK_DASH`, `OPEN_TO_WORK_FORM_ELEMENT_INPUT`.
Persisted queries: `voyagerCoachDashHistory.dc70f7766d12ce299dfc5185b1791ddd`, `voyagerCoachDashOnboarding.0ef95407feac5328254d1171d0e3bf0f`, `voyagerConsentexperienceDashAdConsentInfoView.5179d8c9d155a51a654d9d89a421d99d`, `voyagerContentcreationDashUpdateUrlPreview.8c3e8b48124253235c21f9edfcae557f`, `voyagerEventsDashEventsCardGroupResource.3d383ae89b20ca70e2d2be812ca807f9`, `voyagerFeedDashCreatorExperienceDashboard.f6eb316247e29d053f95b7bbcf824887`, `voyagerFeedDashOccasions.32a5bb34a46dcdc33497167f9a0430e6`, `voyagerFeedDashSponsoredUpdates.2473d31bee24c35806f3d5406e6541d3`, `voyagerFeedDashUpdateActions.c9574c080d218a23f81b0d0834fd1883`, `voyagerGroupsDashGroupAdminSettings.4df6d7054e056304e40a552864a9fbed`, `voyagerGroupsDashGroupAdminSettings.8a7c5490658cb3b99194b10e28d1b6d5`, `voyagerJobsDashAssessmentsTalentAssessmentsSettings.4c298e2b5e6fcff2574d3520826a0942`, `voyagerJobsDashJobAlerts.c72b92f7e0b88a876763ed8716a6be35`, `voyagerJobsDashJobPostingConnectionDetails.d80c2bad195437844120c4bed164aa38`, `voyagerJobsDashJobSeekingPreferencesView.ba43f6674e0e7c0958e61ca09ac817c1`, `voyagerJobsDashJobsFeed.ac6cefb5d1ba73942604e54de43eafd0`, `voyagerJobsDashOpenToWorkPreferencesView.12e9f5e248480be06d86f9307f2b99c1`, `voyagerJobsDashOpenToWorkSegmentPreferences.b11fc2db40fd9f8057a96c6cad54f8cc`, `voyagerJobsTalentBrandDashOrganizationJobs.a8e6b0bf95e66fbf620c9c65b4e9e8ab`, `voyagerSearchDashClusters.75dbd5da79fac1fdb90d4a49fdbb14c9`, `voyagerTalentbrandDashTargetedContents.506d5796ad6e497a408ec57be172938a`.
Response fields: `coachDashHistoryByHistory`, `coachDashOnboarding`, `contentcreationDashUpdateUrlPreviewByUrl`, `doReplaceHashtagsFeedDashCreatorExperienceDashboard`, `doUpdateConsentsConsentexperienceDashAdConsentInfoView`, `eventsDashEventsCardGroupResourceByProfessionalEvent`, `feedDashOccasionsByViewerType`, `feedDashSponsoredUpdatesBySponsoredUpdate`, `feedDashUpdateActionsById`, `groupsDashGroupAdminSettingsById`, `jobsDashAssessmentsTalentAssessmentsSettingsByJobPosting`, `jobsDashJobPostingConnectionDetailsByJobPosting`, `jobsDashJobSeekingPreferencesViewByViewType`, `jobsDashJobsFeedByJobSearch`, `jobsDashOpenToWorkPreferencesViewByProfile`, `jobsDashOpenToWorkSegmentPreferencesByFormElementInputs`, `jobsTalentBrandDashOrganizationJobsByCompany`, `searchDashClustersByAll`, `talentbrandDashTargetedContentsById`, `updateGroupsDashGroupAdminSettings`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachHistoryMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachOnboardingFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachOnboardingWidgetType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachStreamingResponseHistoryWrapper;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/UpdateUrlPreview;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorexperience/dashboard/CreatorDashboardResponseWrapper;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/EventsCardGroup;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SponsoredContentViewContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/Occasion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateActions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupAdminSettings;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobAlert;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingConnectionDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobSeekingPreferencesView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobsFeedCardModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobsFeedMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToWorkPreferencesView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/TalentAssessmentsSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/OrganizationJobs;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/TargetedContent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="19c91bad1bc4dc6c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/OrganizationInterestRepository;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="7364c53b90e20d4e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/company/CompanyRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="c07437f311039b1e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/jobalert/JobAlertCreatorRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="5f5a968a6ff42a61"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/jobalert/JobAlertCreatorRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/JobSearchQuery;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9d2b808e26557aa4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/jobalert/JobAlertCreatorRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="e3e694aeaf98e2a8"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/jobalert/JobAlertCreatorRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/util/ArrayList;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="e9f0eb09644f3df0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/jobpreferences/PayPreferencesRepository;Ljava/util/ArrayList;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/PayPreferenceFormOrigin;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="c2b7b7b452427fe9"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/jobsearch/jserp/JserpRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/JobSearchQuery;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/guide/GuidePromptFetcherRepository$$ExternalSyntheticLambda0;)V
```


<a id="6025270b9c204052"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Landroid/net/Uri;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="50b590ffbdce6c4f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToWorkPreferencesType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="799b76eadddf2978"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="ae7bb90f312c2b3c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/coach/CoachChatRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachQueryContextV2ForInput;Ljava/lang/String;)V
```


<a id="4ddd5781564a4845"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/contentexperience/ConsentInfoViewRepository;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="9c7ffa54aa11be58"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/conversations/comments/CommentActionsDashRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="f66ccbe5cf8de99b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/conversations/comments/CommentActionsDashRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/HashSet;)V
```


<a id="75f62b8ecbb8b44e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/conversations/comments/GraphQLCommentActionsRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentForUpdateWithId;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3e9b4f4152cf8fe7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/conversations/comments/GraphQLPendingCommentsRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="4cf7bc9a51069497"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/conversations/votesdetail/PollSummaryRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="77daa46e30f1bfc3"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Ljava/util/Map;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f76dd6995ce0b81d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/feed/pages/translationsettings/TranslationSettingsRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="882a4bcb86de227c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="ec38fdf2f5b2b6d1"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="e4c96eb67b0e156e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/groups/dash/entity/GroupsPromotionsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPromotionUseCase;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="40e8334f11d1d169"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/json/JSONObject;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="02ba1ec812a8848c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/growth/onboarding/OnboardingDashRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="fd7c7b5afc75bf57"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/growth/onboarding/OnboardingDashRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingUserAction;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="2e5064809a6326f6"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/CandidateInterestMember;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/careers/OrganizationInterestRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="83c5f6129a3fb177"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/events/EventsRepositoryImpl;Ljava/lang/String;Ljava/util/Set;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="c775d4d74f269e5c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;-><init>(Ljava/lang/String;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="76679f621c95ff21"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/coach/CoachChatRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `group` | `register:v0` | Unknown |
| `useCase` | `register:v10` | Unknown |
| `urn` | `toString(register:v10)` | Unknown |
| `page` | `register:v0` | Unknown |
| `referenceId` | `register:v10` | Unknown |
| `sessionRedirect` | `register:v13` | Unknown |
| `typeaheadType` | `field:Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;->pemTracker Lcom/linkedin/android/pem/PemTracker;` | Unknown |
| `preferenceType` | `register:v10` | Unknown |
| `companyUniversalName` | `register:v0` | Unknown |
| `interactionId` | `generateRequestBuilder(field:Lcom/linkedin/android/careers/OrganizationInterestRepository;->graphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/careers/OrganizationInterestRepository;->graphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,voyagerTalentbrandDashCandidateInterestMember.79f1b7460ee955fd9c6d6f61985ad72b,Talentbran` | Unknown |
| `queryContextV2` | `register:v12` | Unknown |
| `sessionId` | `register:v10` | Unknown |

Central routes: `CANDIDATE_INTEREST_MEMBER`, `FEED_SOCIAL_DASH_NORM_COMMENTS`, `GROUPS_DASH_MEMBERSHIPS`, `JOBS_JOB_ALERTS`, `JOB_POSTINGS`, `ONBOARDING_STEP_DASH`.
Persisted queries: `voyagerCoachDashHistory.618886f0c3360a1e04b5459071e959a5`, `voyagerConsentexperienceDashAdConsentInfoView.8d3e29332be6ba583c79249d5db2b4c3`, `voyagerFeedDashDynamicTranslations.d92db237590abf182ae5828483a91878`, `voyagerGroupsDashGroupPromotions.a13ac421fe9489156dfa0eefc9ee0a32`, `voyagerJobsDashMinimumPay.cf335d805def21cf9e67f8c7c0454076`, `voyagerJobsDashOpenToWorkPreferencesForm.a9cc0dac2efc5b5b07b718d317f0f7c5`, `voyagerJobsDashOpenToWorkSuggestionViewModels.6b4b4e58088b9cf2e378412413b5ce3f`, `voyagerSocialDashNormComments.cd3d2a3fd6c9b2881c7cac32847ec05e`, `voyagerSocialDashNormComments.e5d241e394f629991b5784eb2b358e59`, `voyagerTalentbrandDashCandidateInterestMember.79f1b7460ee955fd9c6d6f61985ad72b`, `voyagerTalentbrandDashTargetedContents.eee1de119d688cd4cd5c4dcae7b2c825`.
Response fields: `coachDashHistoryByDeleteHistory`, `consentexperienceDashAdConsentInfoView`, `createSocialDashNormComments`, `doDisableTranslationsForLanguageFeedDashDynamicTranslations`, `doSaveJobsDashMinimumPay`, `groupsDashGroupPromotionsByEligiblePromotions`, `jobsDashOpenToWorkPreferencesForm`, `jobsDashOpenToWorkSuggestionViewModelsByTypeaheadType`, `talentbrandDashCandidateInterestMemberByCompany`, `talentbrandDashTargetedContentsByAdTarget`, `updateSocialDashNormComments`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachHistoryMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachStreamingResponseHistoryWrapper;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TypeaheadFormSuggestionViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModelForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/consentexperience/AdConsentInfoView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPromotion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPromotionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobAlertCreationChannel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToWorkPreferencesForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToWorkPreferencesFormOrigin$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentArticle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentArticleForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentMedia;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentMediaForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/CandidateInterestMember;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/TargetedContent;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/BooleanActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/common/UrnCoercer;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="c99ec77e631cc1e2"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachFeedbackPresenter$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/careers/launchpad/UpdateProfileStepOneViewData;`, `Lcom/linkedin/android/careers/nba/NextBestActionsFeature;`, `Lcom/linkedin/android/conversations/comments/CommentBarCommentData;`, `Lcom/linkedin/android/conversations/comments/CommentCreationState$Error;`, `Lcom/linkedin/android/conversations/comments/CommentCreationState$Pending;`, `Lcom/linkedin/android/conversations/comments/CommentCreationState$Success;`, `Lcom/linkedin/android/conversations/comments/CommentsFeature$CommentsFetchArgument;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachEntryPoint;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionCompletion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/conversations/CommentPreSubmitFriction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/conversations/FrictionRenderModelUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToNextActionsSharePostSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToNextActionsView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SectionContentTypeUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="a6cc3ca87847ff17"></a>

## m

DEX: `classes3.dex`. Return: `com.linkedin.graphql.client.Query`.

```text
Lcom/linkedin/android/coach/CoachImpressionHandler$$ExternalSyntheticOutline0;->m(Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/graphql/client/Query;
```


<a id="15b863ad1715c01e"></a>

## m

DEX: `classes3.dex`. Return: `com.linkedin.graphql.client.Query`.

```text
Lcom/linkedin/android/coach/CoachImpressionHandler$$ExternalSyntheticOutline0;->m(Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/graphql/client/Query;
```


<a id="1bbbcd835ab325de"></a>

## onActionCompleted

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachPromptTrackingData;->onActionCompleted(Lcom/linkedin/android/careers/shared/CachedAttributedText;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultTemplate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`, `Lcom/linkedin/android/profile/components/stateful/ProfileStatefulActionClientInfo$Stateless;`, `Lcom/linkedin/android/search/reusablesearch/entityresults/SearchResultsPrimaryStatefulActionViewData;`. See the model inventory for field types.

<a id="ba751c431237a0b0"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/coach/CoachSiteNavigationTransformer$$ExternalSyntheticLambda0;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `DASH_JOB_APPLICATIONS`.

<a id="b3771577feb2fd0b"></a>

## getRequestForPage

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/coach/CoachSiteNavigationTransformer$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `CONTENT_CREATION_DASH_CONTAINERS`, `HIRING_INVITE_HIRING_PARTNERS`, `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Container;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobHiringPartner;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="6aaa20312923b9b8"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachSplashFeature$1;->onChanged(Ljava/lang/Object;)V
```

Central routes: `MARKETPLACES_SERVICE_QUESTIONNAIRE`.
Model declarations: `Lcom/linkedin/android/notifications/NotificationsConstants;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachOnboardingWidgetType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetContent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`. See the model inventory for field types.

<a id="8884bf05b457dc19"></a>

## run

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachSplashFragment$$ExternalSyntheticLambda5;->run()V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachResponseV2Union$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachResponseV2Union;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachStreamingResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/common/UUID$Builder;`. See the model inventory for field types.

<a id="599edbdbfd55fe3e"></a>

## onChanged$com$linkedin$android$events$detour$EventsDetourManagerLegacy$$ExternalSyntheticLambda2

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachSplashFragment$$ExternalSyntheticLambda6;->onChanged$com$linkedin$android$events$detour$EventsDetourManagerLegacy$$ExternalSyntheticLambda2(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ArtDecoIconName;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ImageUrl$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttribute$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttributeData$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttribute$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttributeData$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventBroadcastTool;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizerEntityUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/event/EventComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/scheduledlive/ScheduledLiveContentComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/navigation/FeedNavigationContext$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerStatus;`, `Lcom/linkedin/android/pegasus/merged/gen/common/Address;`, `Lcom/linkedin/android/pegasus/merged/gen/common/TimeRange;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/AAYQAQR_AAgAAQAAAAAAAB-l_TqyiISkTRmnbzyN7mEQzA.png`.

<a id="605414da48a22c82"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/CoachSplashFragment$$ExternalSyntheticLambda6;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/careers/jobapply/JobApplyFeature;`, `Lcom/linkedin/android/careers/jobdetail/JobDetailToolbarViewData;`, `Lcom/linkedin/android/conversations/reactionsdetail/ReactionsDetailRowViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventBroadcastTool;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizer;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizerBroadcastToolInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizerPreDashUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionTypeCount;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/DeleteJobAlertAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobAlert;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetVisibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/ReactionsMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/Me;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/ScreenContext;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`. See the model inventory for field types.

<a id="12d9c470b182e477"></a>

## onViewCreated

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/digest/CoachDigestFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.samplelib.com/lib/preview/mp3/sample-15s.mp3`.

<a id="0ef9c92655b0f928"></a>

## attachViewData

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/coach/onboarding/CoachChatTopNotificationPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1655947`.
