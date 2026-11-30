# forms: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invoke](#db3650034cf7e83b) | arg0: java.lang.Object |  |
| [onChanged](#afa610b853f9af54) | arg0: java.lang.Object |  |
| [onClick](#14eab942fc9a3020) | arg0: android.content.DialogInterface, arg1: int | JOBS_DASH_JOB_POSTING |
| [onChanged](#128afa8965425249) | arg0: java.lang.Object |  |
| [attachViewData](#1bd6dbd6d9d18752) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [onChanged](#cced42438b31d4bd) | arg0: java.lang.Object |  |
| [invoke](#d9ee816be6d2772b) | arg0: java.lang.Object |  |
| [onChanged$com$linkedin$android$profile$components$view$InlineVerificationComponentFeatureImpl$$ExternalSyntheticLambda1](#6c82d0e103d38552) | arg0: java.lang.Object |  |
| [onChanged$com$linkedin$android$sharing$framework$ShareComposeNewPostFeature$$ExternalSyntheticLambda4](#bbada4d4bb6a5425) | arg0: java.lang.Object |  |
| [onChanged](#4a0d3f00cf908ac8) | arg0: java.lang.Object | GROUPS_RECOMMENDATIONS, voyagerMarketplacesDashServicesPageView.d7fb55e8ccbbacb9a0bbe8bc65b583fc |
| [onChanged](#7a75b8a5ed4fa766) | arg0: java.lang.Object |  |
| [fetchCityList](#fbec0487e895e57b) | arg0: com.linkedin.android.forms.FormLocationElementViewData, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.lang.String, arg3: boolean, arg4: java.lang.String |  |
| [fetchPrimaryManifestUrl](#046c090a39046a3f) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.google.android.gms.internal.auth.zzce | MEDIA_ASSET_STATUS_V2 |
| [parseErrorResponse](#feafd6ed5283c55a) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#cddfa7d0b6fe6e83) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [m](#f6c9e916f27355bf) | arg0: com.linkedin.android.onboarding.graphql.OnboardingGraphQLClient, arg1: java.lang.String, arg2: java.lang.String |  |
| [m](#8a942f5a73f2bab0) | arg0: com.linkedin.android.profile.graphql.ProfileGraphQLClient, arg1: java.lang.String, arg2: java.lang.String |  |
| [<init>](#2d8e9e9d5ff3c5d6) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.Object, arg3: java.lang.Object, arg4: java.lang.Object, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: int |  |
| [<init>](#11e85ff48d476c17) | arg0: com.linkedin.android.consent.TakeoverRepository, arg1: java.lang.Boolean, arg2: java.lang.Boolean, arg3: java.lang.Boolean, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#603c68c16a830d6a) | arg0: com.linkedin.android.conversations.comments.CommentActionsDashRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.JsonModel, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#aae12e126e15d74e) | arg0: com.linkedin.android.conversations.comments.PendingCommentsRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.NormComment, arg4: java.lang.String, arg5: java.lang.String, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentOrigin, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: java.util.Set |  |
| [<init>](#b93d2bada64cee38) | arg0: com.linkedin.android.creator.profile.CreatorProfileRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentCollectionsContentType, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.Integer, arg4: java.lang.String, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#3972012811154c6a) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: java.lang.String, arg4: com.linkedin.android.careers.utils.LocalPartialUpdateUtil$$ExternalSyntheticLambda1, arg5: androidx.collection.ArrayMap |  |
| [<init>](#3d7b0c384ccc846d) | arg0: com.linkedin.android.datamanager.interfaces.RecordTemplateListener, arg1: com.linkedin.android.hiring.jobcreate.JobPostingSubmitRepository, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobPosting, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#9a2075cdda5442a4) | arg0: com.linkedin.android.feed.pages.celebrations.OccasionRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.contentcreation.OccasionType, arg2: java.lang.Boolean, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#10151fe5a3031436) | arg0: com.linkedin.android.forms.FormsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#4049b4a15d7c78a8) | arg0: com.linkedin.android.forms.FormsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadType, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#4d947261edc400f3) | arg0: com.linkedin.android.growth.insightshub.InsightsHubRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.launchpad.actionrecommendation.OriginType, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#06d5fe6824aa73a4) | arg0: com.linkedin.android.hiring.claimjob.ClaimJobRepository, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#114271620b489766) | arg0: com.linkedin.android.hiring.editbudget.JobOwnerEditBudgetRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#b98815a8f0471a7c) | arg0: com.linkedin.android.hiring.editbudget.JobOwnerEditBudgetRepository, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#5092ff59ab5306a3) | arg0: com.linkedin.android.hiring.jobcreate.JobPostingSubmitRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobPostingForUpdateWithId, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#5a7f496657d4e68a) | arg0: com.linkedin.android.marketplaces.servicemarketplace.marketplaceproject.MarketplaceProjectDetailsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.marketplaces.proposals.MarketplaceProjectProposalStatus, arg5: java.lang.String |  |
| [<init>](#965fb5dad955d9d4) | arg0: com.linkedin.android.marketplaces.servicemarketplace.marketplaceproject.MarketplaceProposalDetailsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.marketplaces.proposals.MarketplaceProjectProposalStatus |  |
| [<init>](#8546187836492353) | arg0: com.linkedin.android.marketplaces.servicemarketplace.requestforproposal.RequestForProposalBusinessInquiryRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: androidx.collection.ArrayMap, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#0c5e0842fa79284a) | arg0: com.linkedin.android.marketplaces.servicemarketplace.sellermanagement.MarketplaceProviderProposalSubmissionRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.util.ArrayList, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: java.lang.String |  |
| [<init>](#c2829858c932aa8f) | arg0: com.linkedin.android.marketplaces.servicemarketplace.sellermanagement.MarketplaceProviderProposalSubmissionRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: java.lang.String |  |
| [<init>](#a33cc1f8e1b0e046) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesFormRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: org.json.JSONObject, arg5: java.lang.String, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#82a13eba7ba3c217) | arg0: com.linkedin.android.messaging.repo.ComposeRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.ArrayList, arg4: java.lang.String, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#8aa17173244c0739) | arg0: com.linkedin.android.messaging.repo.RecipientSuggestionRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.List, arg4: java.lang.String, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#be59ad7e490558cf) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentCollectionsContentType, arg1: com.linkedin.android.creator.profile.CreatorProfileRepository, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.Integer, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#b049b896fcb6b001) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.hiring.promote.InboundHirerRepository, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#c1f10fe61dd9cab0) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.search.JobSearchQuery, arg2: com.linkedin.android.guide.GuidePromptFetcherRepository$$ExternalSyntheticLambda0, arg3: com.linkedin.android.careers.jobsearch.semantic.SemanticSearchRepository, arg4: java.lang.String, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#49b7953594419f47) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.gen.common.JsonModel, arg2: com.linkedin.android.hiring.applicants.JobApplicantRejectionRepository, arg3: java.util.List, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [<init>](#c4625d6a14c80a01) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.JsonModel, arg2: java.lang.String, arg3: com.linkedin.android.events.EventsRepositoryImpl, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#522b7dc9ea817b2d) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: org.json.JSONObject, arg3: com.linkedin.android.events.EventsViewerStateRepositoryImpl, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.util.Set, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#904f94d7e7592e4b) |  | FEED_SOCIAL_DASH_NORM_COMMENTS, HIRING_DASH_ONLINE_JOB_FULFILLMENTS, JOBS_DASH_JOB_POSTING, JOB_BUDGETS, JOB_DASH_CANDIDATE_REJECTION_RECORD, MARKETPLACES_PROJECT_PROPOSALS, PROFESSIONAL_EVENTS_DASH, SCHEDULED_CONTENT_DASH_VIEWER_STATE, voyagerConsentexperienceDashNotificationsConsent.84eae806d01e34cfacc30ab381bb073c, voyagerDashGeo.3181bcf43a44575f2af7923d60e4db01, voyagerFeedDashProfileUpdates.0eca9370b06d2598e5b0831c6e806f8b, voyagerGroupsDashGroupMemberships.51b95b774f55b38d89b7342f0b7c6041, voyagerHiringDashHireNowInboundHirers.40c59fd5e4fac52cba90a076e0f9ca6c, voyagerIdentityDashProfileTypeaheadFormSuggestionViewModels.7980424ff29d00d2aee8767860705888, voyagerLaunchpadDashActionRecommendationViews.7b7f37768b80598901c88bf3aa8068de, voyagerMarketplacesDashProposalSubmissionForm.738d8a960735c034c49c0283495b4bc1, voyagerMarketplacesDashProposalSubmissionForm.7cf8f01f5a7bcedb339fc15dd38363df, voyagerMarketplacesDashServiceMarketplaceEngagement.8546859034a35bf70bd2d36aeb28ba18 |
| [<clinit>](#acd36e01ccbc0f3c) |  |  |
| [getDataBinder](#c9ac101dd623fb64) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#b9e26680544c6949) |  |  |
| [getDataBinder](#911bb91b4b7fe5c0) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="db3650034cf7e83b"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/forms/BaseFormSectionPresenter$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/feed/pages/shareactions/FeedShareActionsBottomSheetFragment;`, `Lcom/linkedin/android/groups/dash/entity/plus/GroupsPlusViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttributeData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/actor/ActorComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/RateTheAppContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialContent;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/games/`.

<a id="afa610b853f9af54"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormButtonPresenter$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/events/create/EventOrganizerSuggestionsPresenter;`, `Lcom/linkedin/android/events/manage/EventInvitedMemberViewData;`, `Lcom/linkedin/android/events/manage/EventsManageParticipantAction;`, `Lcom/linkedin/android/feed/framework/plugin/groupsactions/joingroup/JoinGroupActionRequester;`, `Lcom/linkedin/android/forms/FormDatePickerElementViewData;`, `Lcom/linkedin/android/forms/FormElementUpdatedEventResponse;`, `Lcom/linkedin/android/media/ingester/job/IngestionTask;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ImageReference;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventManageParticipant;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizer;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizerEntityUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventRole;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventRoleAssignment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TriggerAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/commentary/CommentaryComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/commentary/CommentaryComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LargeSingleVideoComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LargeSingleVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/CelebrationTemplate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/Occasion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/help/linkedin/answer/99576`.

<a id="14eab942fc9a3020"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormButtonPresenter$1$$ExternalSyntheticLambda0;->onClick(Landroid/content/DialogInterface;I)V
```

Central routes: `JOBS_DASH_JOB_POSTING`.
Model declarations: `Lcom/linkedin/android/hiring/dashboard/JobOwnerViewTopCardFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupAdminSettingsForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupAdminSettingsForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalCriteriaForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalIndustryCriterionForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalJobTitleCriterionForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalSettingEnum;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalSettingsForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalSkillCriterionForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/IndustryV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/StandardizedTitle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/StandardizedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TargetUrnUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`. See the model inventory for field types.

<a id="128afa8965425249"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormLocationPresenter$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/feed/pages/controlmenu/SubActionsMenuData;`, `Lcom/linkedin/android/feed/pages/shareactions/FeedShareWithRepostActionsBottomSheetFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventRoleAssignment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FeedMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/SubActionsMenu;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateActions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/merged/gen/common/Address;`, `Lcom/linkedin/android/pegasus/merged/gen/common/TimeRange;`. See the model inventory for field types.

<a id="1bd6dbd6d9d18752"></a>

## attachViewData

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormRadioButtonEntitySelectableElementPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormSelectableOptionViewData;`. See the model inventory for field types.

<a id="cced42438b31d4bd"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsFeatureImpl$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionModel;`, `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/groups/dash/entity/GroupsRepostViewData;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantItemViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/ContextualSuggestionsTriggers;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/OptionUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TextSelectableOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TypeaheadFormSuggestionViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplicantsManagementSettings$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplication;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/ssr-login/passwordless-email-login`.

<a id="d9ee816be6d2772b"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/forms/FormsFeatureImpl$$ExternalSyntheticLambda2;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/groups/autoapproval/GroupsUpdateGroupAdminSettingsArgument;`, `Lcom/linkedin/android/growth/onboarding/opento/JserpLandingData;`, `Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingEducationFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/ContextualSuggestionsTriggersEndpoint;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/LegacyEdgeBuildingCohort;`. See the model inventory for field types.

<a id="6c82d0e103d38552"></a>

## onChanged$com$linkedin$android$profile$components$view$InlineVerificationComponentFeatureImpl$$ExternalSyntheticLambda1

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsFeatureImpl$$ExternalSyntheticLambda3;->onChanged$com$linkedin$android$profile$components$view$InlineVerificationComponentFeatureImpl$$ExternalSyntheticLambda1(Ljava/lang/Object;)V
```


<a id="bbada4d4bb6a5425"></a>

## onChanged$com$linkedin$android$sharing$framework$ShareComposeNewPostFeature$$ExternalSyntheticLambda4

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsFeatureImpl$$ExternalSyntheticLambda3;->onChanged$com$linkedin$android$sharing$framework$ShareComposeNewPostFeature$$ExternalSyntheticLambda4(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponse;`, `Lcom/linkedin/android/sharing/compose/dash/ShareData;`. See the model inventory for field types.

<a id="4a0d3f00cf908ac8"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsFeatureImpl$$ExternalSyntheticLambda3;->onChanged(Ljava/lang/Object;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `companyUrn` | `toString(field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;->entityUrn Lcom/linkedin/android/pegasus/gen/common/Urn;)` | Unknown |

Central routes: `GROUPS_RECOMMENDATIONS`.
Persisted queries: `voyagerMarketplacesDashServicesPageView.d7fb55e8ccbbacb9a0bbe8bc65b583fc`.
Response fields: `marketplacesDashServicesPageViewByCompany`.
Model declarations: `Lcom/linkedin/android/careers/jobcard/tracking/JobCardTrackingMetadataViewData;`, `Lcom/linkedin/android/forms/FormLocationElementViewData;`, `Lcom/linkedin/android/messaging/attachment/PendingAttachment$Video;`, `Lcom/linkedin/android/messaging/downloads/manager/IngestionJobData;`, `Lcom/linkedin/android/messaging/report/ReportSdkHelper$ReportEntityInvokerParameters;`, `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/messenger/data/model/MessageItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/FeedbackData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PromptComponentV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PromptDataV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PromptHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventManageParticipant;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventRole;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventRoleAssignment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/repost/Repost;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/JoinRecommendationPerformedAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TargetUrnUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation;`, `Lcom/linkedin/android/pegasus/gen/messenger/ConversationAdsContent;`, `Lcom/linkedin/android/pegasus/gen/messenger/ConversationContentMetadata;`, `Lcom/linkedin/android/pegasus/gen/messenger/CreativeAdsReportingInfo;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessageAdRenderContent;`, `Lcom/linkedin/android/pegasus/gen/messenger/RenderContent;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/MediaUploadType;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;`. See the model inventory for field types.

<a id="7a75b8a5ed4fa766"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsFeatureImpl$$ExternalSyntheticLambda5;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/forms/FormLocationElementViewData;`, `Lcom/linkedin/android/forms/FormSelectableOptionViewData;`, `Lcom/linkedin/android/infra/sdui/ComponentResponseContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessagingParticipant;`, `Lcom/linkedin/android/premium/analytics/RequestContext;`. See the model inventory for field types.

<a id="fbec0487e895e57b"></a>

## fetchCityList

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsFeatureImpl;->fetchCityList(Lcom/linkedin/android/forms/FormLocationElementViewData;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;ZLjava/lang/String;)V
```


<a id="046c090a39046a3f"></a>

## fetchPrimaryManifestUrl

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsPEMConfig;->fetchPrimaryManifestUrl(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/google/android/gms/internal/auth/zzce;)V
```

Central routes: `MEDIA_ASSET_STATUS_V2`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/contentcreation/shared/MediaAssetStatus;`. See the model inventory for field types.

<a id="feafd6ed5283c55a"></a>

## parseErrorResponse

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/forms/FormsPEMConfig;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="cddfa7d0b6fe6e83"></a>

## parseSuccessResponse

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/forms/FormsPEMConfig;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="f6c9e916f27355bf"></a>

## m

DEX: `classes3.dex`. Return: `com.linkedin.graphql.client.Query`.

```text
Lcom/linkedin/android/forms/FormsRepository$1$$ExternalSyntheticOutline0;->m(Lcom/linkedin/android/onboarding/graphql/OnboardingGraphQLClient;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/graphql/client/Query;
```


<a id="8a942f5a73f2bab0"></a>

## m

DEX: `classes3.dex`. Return: `com.linkedin.graphql.client.Query`.

```text
Lcom/linkedin/android/forms/FormsRepository$1$$ExternalSyntheticOutline0;->m(Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/graphql/client/Query;
```


<a id="2d8e9e9d5ff3c5d6"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="11e85ff48d476c17"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/consent/TakeoverRepository;Ljava/lang/Boolean;Ljava/lang/Boolean;Ljava/lang/Boolean;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="603c68c16a830d6a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/conversations/comments/CommentActionsDashRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="aae12e126e15d74e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/conversations/comments/PendingCommentsRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentOrigin;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;)V
```


<a id="b93d2bada64cee38"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/creator/profile/CreatorProfileRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/Integer;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3972012811154c6a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Ljava/lang/String;Lcom/linkedin/android/careers/utils/LocalPartialUpdateUtil$$ExternalSyntheticLambda1;Landroidx/collection/ArrayMap;)V
```


<a id="3d7b0c384ccc846d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;Lcom/linkedin/android/hiring/jobcreate/JobPostingSubmitRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="9a2075cdda5442a4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/feed/pages/celebrations/OccasionRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/OccasionType;Ljava/lang/Boolean;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="10151fe5a3031436"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/forms/FormsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="4049b4a15d7c78a8"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/forms/FormsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="4d947261edc400f3"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/growth/insightshub/InsightsHubRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/OriginType;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="06d5fe6824aa73a4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/hiring/claimjob/ClaimJobRepository;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="114271620b489766"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/hiring/editbudget/JobOwnerEditBudgetRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="b98815a8f0471a7c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/hiring/editbudget/JobOwnerEditBudgetRepository;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="5092ff59ab5306a3"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/hiring/jobcreate/JobPostingSubmitRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingForUpdateWithId;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="5a7f496657d4e68a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProjectDetailsRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalStatus;Ljava/lang/String;)V
```


<a id="965fb5dad955d9d4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProposalDetailsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalStatus;)V
```


<a id="8546187836492353"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalBusinessInquiryRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Landroidx/collection/ArrayMap;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="0c5e0842fa79284a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceProviderProposalSubmissionRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="c2829858c932aa8f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceProviderProposalSubmissionRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="a33cc1f8e1b0e046"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesFormRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lorg/json/JSONObject;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="82a13eba7ba3c217"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/messaging/repo/ComposeRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/ArrayList;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="8aa17173244c0739"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/messaging/repo/RecipientSuggestionRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/List;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="be59ad7e490558cf"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;Lcom/linkedin/android/creator/profile/CreatorProfileRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/Integer;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="b049b896fcb6b001"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/hiring/promote/InboundHirerRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="c1f10fe61dd9cab0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/JobSearchQuery;Lcom/linkedin/android/guide/GuidePromptFetcherRepository$$ExternalSyntheticLambda0;Lcom/linkedin/android/careers/jobsearch/semantic/SemanticSearchRepository;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="49b7953594419f47"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/hiring/applicants/JobApplicantRejectionRepository;Ljava/util/List;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="c4625d6a14c80a01"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Ljava/lang/String;Lcom/linkedin/android/events/EventsRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="522b7dc9ea817b2d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/events/EventsViewerStateRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="904f94d7e7592e4b"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/forms/FormsRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `marketplaceProjectProposalUrn` | `toString(register:v14)` | Unknown |
| `proposalDetailsAnswers` | `toFormElementInputForInputList(register:v12)` | Unknown |
| `marketplaceProject` | `register:v13` | Unknown |
| `projectProposalUrn` | `register:v14` | Unknown |
| `projectUrn` | `register:v13` | Unknown |
| `providerUrn` | `register:v14` | Unknown |
| `entity` | `build(register:v0)` | Unknown |
| `originType` | `register:v12` | Unknown |
| `useCase` | `INSIGHTS_HUB_FREEMIUM` | Unknown |
| `originContext` | `register:v13` | Unknown |
| `searchFilters` | `register:v15` | Unknown |
| `actionType` | `register:v13` | Unknown |
| `groupUrn` | `toString(register:v14)` | Unknown |
| `memberProfileIds` | `register:v12` | Unknown |
| `formElementInputs` | `toFormElementInputForInputList(register:v13)` | Unknown |
| `typeaheadType` | `register:v14` | Unknown |
| `profileUrn` | `toString(register:v12)` | Unknown |
| `count` | `register:v15` | Unknown |
| `enableConnectionsNotificationConsent` | `register:v14` | Unknown |
| `enableJobsNotificationConsent` | `register:v12` | Unknown |
| `enablePostsNotificationConsent` | `register:v15` | Unknown |
| `countryGeoUrn` | `register:v13` | Unknown |
| `postalCode` | `register:v14` | Unknown |

Central routes: `FEED_SOCIAL_DASH_NORM_COMMENTS`, `HIRING_DASH_ONLINE_JOB_FULFILLMENTS`, `JOBS_DASH_JOB_POSTING`, `JOB_BUDGETS`, `JOB_DASH_CANDIDATE_REJECTION_RECORD`, `MARKETPLACES_PROJECT_PROPOSALS`, `PROFESSIONAL_EVENTS_DASH`, `SCHEDULED_CONTENT_DASH_VIEWER_STATE`.
Persisted queries: `voyagerConsentexperienceDashNotificationsConsent.84eae806d01e34cfacc30ab381bb073c`, `voyagerDashGeo.3181bcf43a44575f2af7923d60e4db01`, `voyagerFeedDashProfileUpdates.0eca9370b06d2598e5b0831c6e806f8b`, `voyagerGroupsDashGroupMemberships.51b95b774f55b38d89b7342f0b7c6041`, `voyagerHiringDashHireNowInboundHirers.40c59fd5e4fac52cba90a076e0f9ca6c`, `voyagerIdentityDashProfileTypeaheadFormSuggestionViewModels.7980424ff29d00d2aee8767860705888`, `voyagerLaunchpadDashActionRecommendationViews.7b7f37768b80598901c88bf3aa8068de`, `voyagerMarketplacesDashProposalSubmissionForm.738d8a960735c034c49c0283495b4bc1`, `voyagerMarketplacesDashProposalSubmissionForm.7cf8f01f5a7bcedb339fc15dd38363df`, `voyagerMarketplacesDashServiceMarketplaceEngagement.8546859034a35bf70bd2d36aeb28ba18`.
Response fields: `createHiringDashHireNowInboundHirers`, `dashGeoByFindLocations`, `doCreateEngagementForProviderUrnMarketplacesDashServiceMarketplaceEngagement`, `doSubmitProposalV2MarketplacesDashProposalSubmissionForm`, `doUpdateConsentexperienceDashNotificationsConsent`, `doUpdateMembershipsGroupsDashGroupMemberships`, `feedDashProfileUpdatesByMemberShareProfileActivity`, `identityDashProfileTypeaheadFormSuggestionViewModelsByTypeaheadType`, `launchpadDashActionRecommendationViewsByUseCaseForInsightHub`, `marketplacesDashProposalSubmissionFormByMarketplaceProject`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/assessments/CandidateRejectionRecord;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TypeaheadFormSuggestionViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/UpdateGroupMembershipsResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/InboundHirerForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/InboundHirerSource;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobAlertCreationChannel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/ActionRecommendationView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/CreateEngagementResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProject;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/CreateProposalResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposal;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalSubmissionForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageUpsertResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/batch/BatchCreateBuilder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="acd36e01ccbc0f3c"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="c9ac101dd623fb64"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/forms/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="b9e26680544c6949"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/forms/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="911bb91b4b7fe5c0"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/forms/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
