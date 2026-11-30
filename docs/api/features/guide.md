# guide: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#7ea3ee16ba857018) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.guide.bionic.GuideProviderFactory, arg3: com.linkedin.android.bionic.messaging.BionicMessagingManager, arg4: java.util.List, arg5: com.linkedin.android.guide.GuideSessionManager, arg6: com.linkedin.android.tracking.sensor.MetricsSensor, arg7: android.os.Bundle |  |
| [onChanged](#f371369b163a0990) | arg0: java.lang.Object |  |
| [onChanged](#12fb6f4668b2e3b9) | arg0: java.lang.Object |  |
| [sendCancelAPI$1](#f586602034cec93a) | arg0: java.lang.String, arg1: boolean | voyagerGuideDashMessage.b4ff46e53e15b7af195ba5b0525305b2 |
| [onClick](#8855c5673c8ed13f) | arg0: android.view.View |  |
| [run](#4d88a6df4eb796c7) |  |  |
| [<init>](#82a33c1c5fc2a402) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.Object, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [<init>](#6e9daca2530d752a) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.Object, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [<init>](#d8167fb5b0414474) | arg0: com.linkedin.android.growth.onboarding.PositionRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9ce471b13ee2ae3d) | arg0: com.linkedin.android.growth.onboarding.UnderageRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#33c040a368660141) | arg0: com.linkedin.android.growth.registration.join.JoinRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d98d2ed94efa538c) | arg0: com.linkedin.android.guide.GuideChatRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.actions.SalesNavigatorSaveStateForUpdateWithId, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#bea9148845106b02) | arg0: com.linkedin.android.hiring.JobPostingRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#574cfb823368b429) | arg0: com.linkedin.android.hiring.JobPostingRepository, arg1: java.util.ArrayList, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#9a01fb600a5b4c15) | arg0: com.linkedin.android.hiring.applicants.JobApplicantRejectionRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#052127855e0e8e57) | arg0: com.linkedin.android.hiring.hero.HiringIntentRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#df2ef6c69342167c) | arg0: com.linkedin.android.hiring.jobcreate.JobCreateRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.util.HashSet |  |
| [<init>](#b59092b70a65d621) | arg0: com.linkedin.android.hiring.jobcreate.JobPostingTitleRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#165dadc5cd7fe706) | arg0: com.linkedin.android.hiring.jobcreate.JobPostingValidateRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobPostingForInput, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#15121a852294b478) | arg0: com.linkedin.android.hiring.opento.ViewHiringOpportunitiesRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#59d2211e946684a6) | arg0: com.linkedin.android.hiring.promote.InboundHirerRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#9ea739446168a737) | arg0: com.linkedin.android.hiring.trust.VerifiedHiringV2Repository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#83a4a3b66367329a) | arg0: com.linkedin.android.learning.jobpreferences.internalpreferences.OpenToInternalPreferencesRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#236a040749f1f5b0) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesHubRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#f9b49e6513b6197f) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesViewRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#1bddb16228d89bc3) | arg0: com.linkedin.android.messaging.repo.LinkToChatRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#5fef8ff3dd023851) | arg0: com.linkedin.android.messaging.videomeeting.MessagingCreateVideoMeetingRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.VirtualMeetingProviderType, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#54fcc488788f6924) | arg0: com.linkedin.android.messaging.videomeeting.MessagingCreateVideoMeetingRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#f328f04a56e84eed) | arg0: java.lang.String, arg1: com.linkedin.android.media.pages.mediaviewer.MediaViewerVideoListRepository, arg2: java.util.ArrayList, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#abfc4292bc0dd7ca) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.hiring.JobPostingNextBestAction, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#911e874479913483) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobPosting, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#c223ab100f5812d0) | arg0: org.json.JSONObject, arg1: com.linkedin.android.hiring.opento.ManageHiringOpportunitiesRepository, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#261f443468275c10) |  | DASH_JOB_OPEN_TO_HIRING_SHOW_CASE, DASH_UNDERAGE_CHECK, LAUNCH_ALERT, MESSAGING_CONVERSATION_ACCESS_CODE_PREVIEWS, MESSAGING_VIDEO_MEETING_PROVIDER_AUTH_INFO, SAME_NAME_DIRECTORY, voyagerAssessmentsDashCandidateRejectionRecords.b62a6794b804e4e765b9549fb8417444, voyagerFeedDashVideoThemes.1ec106f1e3007bbd8a019c0e2bfda939, voyagerHiringDashHireNowJobPostings.c48a5b8e40394bad6e13acfb547b57bf, voyagerHiringDashHiringMessages.20f704e65974d6bed0935e7bb79b6ed5, voyagerHiringDashJobStandardizedFields.e7a841bdd420adad8e34bba281316331, voyagerIdentityDashProfiles.393d7e5304c99edba21c8247d348fb9b, voyagerIdentityDashProfiles.9395c89ea3ca84922a56bd2334313501, voyagerIdentityDashSalesNavigatorSaveStates.913cf83da77a44cb72182225cd23173d, voyagerJobsDashJobPostingVerifications.aa43916ae87f7804e41ba2ac9eb33a68, voyagerJobsDashJobPostings.0366072e523c1781a18e11b2c504663c, voyagerJobsDashJobPostings.52c10387a6e6e67ca322ae40a32e84d0, voyagerJobsDashOpenToInternalMobilityPreferencesView.b30cda5563b902677bd266b07c95d3db, voyagerMarketplacesDashMarketplaceProjectProposals.91987b03f58064a06b9cd61f8e7c75af, voyagerMarketplacesDashMarketplaceReviews.da7e066b1bf1e56af03a375787bc45be, voyagerMarketplacesDashServiceMarketplaceRequestDetails.e8b226d15033ea35eaef3651744fbe4f, voyagerMessagingDashProfileVideos.74487e5dd07899fc3b461e96bd1713b0, voyagerOrganizationDashCompanies.0f6f05f6598b9e66cb391562c0329690, voyagerOrganizationDashCompanies.1a935487e292c3d42bd3a080197a1097 |
| [attachViewData](#c7b94cab5db869de) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [onClick](#8ad34e79d0798220) | arg0: android.view.View |  |
| [sendMessageV2](#bb85e0a583fc4930) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.guide.GuideQueryContextForInput, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [onResponse](#4ab023a2e70af636) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [onClick](#5a966a6632879de4) | arg0: android.view.View |  |
| [onClick](#780ea8d0d7e76d50) | arg0: android.view.View |  |
| [invoke](#ef1bf6e73b9db1c8) | arg0: java.lang.Object |  |
| [invoke](#e6b2762a7119390f) | arg0: java.lang.Object |  |
| [findBySyncToken](#5d3bb0cf9104ef06) | arg0: com.linkedin.android.bionic.messaging.models.BionicUseCase, arg1: java.lang.String, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerGuideDashBionicConversationV2.2d3bbfabd8fe3b7fc68cbeb3d0562ea3 |
| [get](#bfb65930e1983cd0) | arg0: com.linkedin.android.bionic.messaging.models.BionicUseCase, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerGuideDashBionicConversationV2.c01039c74c4984e5f8c743fbe3d46fda |
| [getRealtimeAuthorization](#37761e93308a75ca) | arg0: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerGuideDashBionicRealtimeAuthV2.f2b0fede42d18d9ab0d6a3d75408627d |
| [findBySyncToken](#c64b55e45a713d7c) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerGuideDashBionicMessageV2.af0e9714103b3fd3fbb1288a1614fd14 |
| [<clinit>](#144ec851cb756c4f) |  |  |
| [getDataBinder](#ac89f3852306cf91) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#d1376b7327b2ed0d) |  | voyagerCoachDashGaiRealtimeDecoration.bb7776eace02cec0b2451538a7ff795c, voyagerCoachDashHistory.8b73fcbab79bf3c525b412f3cdcab720, voyagerCoachDashHistory.fabe1242b6046c41a3279b3eeb6e3611, voyagerCoachDashPrompt.8047f04b0b2f5eb1f688592c9516a1e6, voyagerCoachDashPrompt.cb023b85356f5be0e9f38f0230e5ace7, voyagerGuideDashBionicConversationV2.2d3bbfabd8fe3b7fc68cbeb3d0562ea3, voyagerGuideDashBionicConversationV2.c01039c74c4984e5f8c743fbe3d46fda, voyagerGuideDashBionicMessageV2.af0e9714103b3fd3fbb1288a1614fd14, voyagerGuideDashBionicMessageV2.cd90671ec95e6db09ef57d31fdafc686, voyagerGuideDashBionicRealtimeAuthV2.f2b0fede42d18d9ab0d6a3d75408627d, voyagerGuideDashFetchPrompts.9bde7b11395e27aa8420e3ff8b060b52, voyagerGuideDashMessage.ab33d8e620afb2dbff62e31a4b426c8f, voyagerGuideDashMessage.b4ff46e53e15b7af195ba5b0525305b2, voyagerGuideDashMessagingMessageDecoration.d23f5e9aa00dfeb10e07561a52f1af8a, voyagerGuideDashRealtimeDecoration.bacdd753ce0403faabd398a7ccba417b, voyagerIdentityDashSalesNavigatorSaveStates.913cf83da77a44cb72182225cd23173d, voyagerOrganizationDashCompanies.0f6f05f6598b9e66cb391562c0329690 |
| [<init>](#a638220ccdbaa218) |  |  |
| [onMenuPopupClick](#406863dca80d449f) | arg0: android.view.View, arg1: java.lang.Object, arg2: com.linkedin.android.infra.ui.popupmenu.MenuPopupActionModel |  |
| [onClick](#c261aa8c7b77e05e) | arg0: android.view.View |  |
| [<clinit>](#8b26010b41c9af0c) |  |  |
| [getDataBinder](#075dfd48049f8b8a) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="7ea3ee16ba857018"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideBaseStreamingFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/guide/bionic/GuideProviderFactory;Lcom/linkedin/android/bionic/messaging/BionicMessagingManager;Ljava/util/List;Lcom/linkedin/android/guide/GuideSessionManager;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Landroid/os/Bundle;)V
```


<a id="f371369b163a0990"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/hiring/applicants/JobApplicantDetailsTopCardPresenter;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantItemViewData;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantSendRejectionEmailViewData;`, `Lcom/linkedin/android/hiring/jobcreate/JobPostingTitleAggregateResponse;`, `Lcom/linkedin/android/hiring/onestepposting/JobPostingPreviewFeature;`, `Lcom/linkedin/android/infra/CoachAggregateResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachResponseV2Union;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachSources;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideEntityAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingComponent$PrimaryActionResolutionResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingComponent$SecondaryActionResolutionResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingPrompt;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuidePrompt;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/EmploymentStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplication;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingFlowEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/WorkplaceType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStep;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/batch/BatchCreate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CreateIdEntityStatus;`. See the model inventory for field types.

<a id="12fb6f4668b2e3b9"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatFeature$$ExternalSyntheticLambda5;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/hiring/applicants/JobApplicantDetailsTopCardViewData;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantItemViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplicantsManagementSettings;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/SalesNavigatorSaveState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/UnlockCourseResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="f586602034cec93a"></a>

## sendCancelAPI$1

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatFeature;->sendCancelAPI$1(Ljava/lang/String;Z)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `sessionId` | `register:v0` | Unknown |
| `interactionId` | `register:v10` | Unknown |
| `queryContext` | `field:Lcom/linkedin/android/guide/GuideChatFeature;->guideQueryContext Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideQueryContextForInput;` | Unknown |
| `metadata` | `register:v1` | Unknown |

Persisted queries: `voyagerGuideDashMessage.b4ff46e53e15b7af195ba5b0525305b2`.
Response fields: `doCancelGuideDashMessage`.
Model declarations: `Lcom/linkedin/android/guide/GuideChatFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideConversationMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideConversationMetadataForInput$Builder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="8855c5673c8ed13f"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatFragment$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/guide/GuideCopyableTextViewData;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantAutoRateGoodFitBottomSheetFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStepType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingUserAction;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/124864`.

<a id="4d88a6df4eb796c7"></a>

## run

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatManager$$ExternalSyntheticLambda0;->run()V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachResponseV2Union$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPermissionsForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPagePermissionsForInput$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/common/UUID$Builder;`. See the model inventory for field types.

<a id="82a33c1c5fc2a402"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="6e9daca2530d752a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="d8167fb5b0414474"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/growth/onboarding/PositionRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9ce471b13ee2ae3d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/growth/onboarding/UnderageRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="33c040a368660141"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/growth/registration/join/JoinRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d98d2ed94efa538c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/guide/GuideChatRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/SalesNavigatorSaveStateForUpdateWithId;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="bea9148845106b02"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/JobPostingRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="574cfb823368b429"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/JobPostingRepository;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="9a01fb600a5b4c15"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/applicants/JobApplicantRejectionRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="052127855e0e8e57"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/hero/HiringIntentRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="df2ef6c69342167c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/jobcreate/JobCreateRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/HashSet;)V
```


<a id="b59092b70a65d621"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/jobcreate/JobPostingTitleRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="165dadc5cd7fe706"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/jobcreate/JobPostingValidateRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="15121a852294b478"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/opento/ViewHiringOpportunitiesRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="59d2211e946684a6"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/promote/InboundHirerRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="9ea739446168a737"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/hiring/trust/VerifiedHiringV2Repository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="83a4a3b66367329a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/learning/jobpreferences/internalpreferences/OpenToInternalPreferencesRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="236a040749f1f5b0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesHubRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f9b49e6513b6197f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="1bddb16228d89bc3"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/messaging/repo/LinkToChatRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="5fef8ff3dd023851"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProviderType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="54fcc488788f6924"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f328f04a56e84eed"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/media/pages/mediaviewer/MediaViewerVideoListRepository;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="abfc4292bc0dd7ca"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingNextBestAction;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="911e874479913483"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="c223ab100f5812d0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;-><init>(Lorg/json/JSONObject;Lcom/linkedin/android/hiring/opento/ManageHiringOpportunitiesRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="261f443468275c10"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/guide/GuideChatRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `messagingDashProfileVideosId` | `toString(register:v12)` | Unknown |
| `videoThemeUrns` | `createPageInstanceHeader(register:v15)` | Unknown |
| `marketplaceReviewUrn` | `register:v12` | Unknown |
| `marketplaceProjectProposalUrn` | `register:v12` | Unknown |
| `marketplaceRequestUrns` | `singletonList(register:v12)` | Unknown |
| `jobPostingVerificationUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/learning/jobpreferences/internalpreferences/OpenToInternalPreferencesRepository;->internalMobilityGraphQLClient Lcom/linkedin/android/internalmobility/graphql/InternalMobilityGraphQLClient;,new:Lcom/linkedin/graphql/client/Query;.setQueryName(JobsDashOpenToInternalMobilityPreferencesView))` | Unknown |
| `marketplaceRequestUrns` | `toString(generateRequestBuilder(field:Lcom/linkedin/android/hiring/trust/VerifiedHiringV2Repository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/hiring/trust/VerifiedHiringV2Repository;->careersGraphQLClient Lcom/linkedin/android/careers/gra)` | Unknown |
| `entryPoint` | `BUDGET` | Unknown |
| `jobPosting` | `createPageInstanceHeader(register:v15)` | Unknown |
| `title` | `generateRequestBuilder(field:Lcom/linkedin/android/hiring/jobcreate/JobPostingValidateRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/hiring/jobcreate/JobPostingValidateRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,voyagerJobsDashJobPostings.0366072e523c1781a18e11b2c504663c,V` | Unknown |
| `marketplaceRequestUrns` | `toString(field:Lcom/linkedin/android/hiring/jobcreate/JobCreateRepository;->pemTracker Lcom/linkedin/android/pem/PemTracker;)` | Unknown |
| `candidateRejectionRecordUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/hiring/hero/HiringIntentRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/hiring/hero/HiringIntentRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,voyagerHiringDashHiringMessages.20f704e65974d6bed0935e7bb79b6ed5,HiringIntentCreati` | Unknown |
| `jobPostingUrns` | `createPageInstanceHeader(register:v15)` | Unknown |
| `jobPostingUrns` | `register:v12` | Unknown |
| `entity` | `register:v12` | Unknown |

Central routes: `DASH_JOB_OPEN_TO_HIRING_SHOW_CASE`, `DASH_UNDERAGE_CHECK`, `LAUNCH_ALERT`, `MESSAGING_CONVERSATION_ACCESS_CODE_PREVIEWS`, `MESSAGING_VIDEO_MEETING_PROVIDER_AUTH_INFO`, `SAME_NAME_DIRECTORY`.
Persisted queries: `voyagerAssessmentsDashCandidateRejectionRecords.b62a6794b804e4e765b9549fb8417444`, `voyagerFeedDashVideoThemes.1ec106f1e3007bbd8a019c0e2bfda939`, `voyagerHiringDashHireNowJobPostings.c48a5b8e40394bad6e13acfb547b57bf`, `voyagerHiringDashHiringMessages.20f704e65974d6bed0935e7bb79b6ed5`, `voyagerHiringDashJobStandardizedFields.e7a841bdd420adad8e34bba281316331`, `voyagerIdentityDashProfiles.393d7e5304c99edba21c8247d348fb9b`, `voyagerIdentityDashProfiles.9395c89ea3ca84922a56bd2334313501`, `voyagerIdentityDashSalesNavigatorSaveStates.913cf83da77a44cb72182225cd23173d`, `voyagerJobsDashJobPostingVerifications.aa43916ae87f7804e41ba2ac9eb33a68`, `voyagerJobsDashJobPostings.0366072e523c1781a18e11b2c504663c`, `voyagerJobsDashJobPostings.52c10387a6e6e67ca322ae40a32e84d0`, `voyagerJobsDashOpenToInternalMobilityPreferencesView.b30cda5563b902677bd266b07c95d3db`, `voyagerMarketplacesDashMarketplaceProjectProposals.91987b03f58064a06b9cd61f8e7c75af`, `voyagerMarketplacesDashMarketplaceReviews.da7e066b1bf1e56af03a375787bc45be`, `voyagerMarketplacesDashServiceMarketplaceRequestDetails.e8b226d15033ea35eaef3651744fbe4f`, `voyagerMessagingDashProfileVideos.74487e5dd07899fc3b461e96bd1713b0`, `voyagerOrganizationDashCompanies.0f6f05f6598b9e66cb391562c0329690`, `voyagerOrganizationDashCompanies.1a935487e292c3d42bd3a080197a1097`.
Response fields: `assessmentsDashCandidateRejectionRecordsById`, `doConvertToHireNowJobPostingHiringDashHireNowJobPostings`, `doSendHiringIntentCreationMessageHiringDashHiringMessages`, `doValidateFieldsJobsDashJobPostings`, `hiringDashJobStandardizedFieldsByTitle`, `jobsDashJobPostingVerificationsById`, `jobsDashOpenToInternalMobilityPreferencesViewByProfile`, `marketplacesDashMarketplaceProjectProposalsById`, `marketplacesDashMarketplaceReviewsById`, `messagingDashProfileVideosById`, `updateIdentityDashSalesNavigatorSaveStates`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/assessments/CandidateRejectionRecord;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobStandardizedFields;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingValidationResults;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingVerification;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OpenToInternalMobilityPreferencesView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceRequestDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposal;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/ProfileVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoTheme;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/BooleanActionResponse;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/seo/SameNameProfileResult;`, `Lcom/linkedin/android/pegasus/gen/voyager/messaging/ConversationAccessCodePreview;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/messaging`.

<a id="c7b94cab5db869de"></a>

## attachViewData

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideChatTopNotificationPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1655947`.

<a id="8ad34e79d0798220"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideErrorPresenter$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/forms/FormSelectableOptionViewData;`, `Lcom/linkedin/android/groups/dash/autoapproval/GroupsCriteriaChipItemViewData;`, `Lcom/linkedin/android/groups/dash/autoapproval/GroupsPreApprovalConditionsChipItemViewData;`, `Lcom/linkedin/android/groups/dash/entity/plus/GroupsPlusActionViewData;`, `Lcom/linkedin/android/groups/dash/entity/searchbar/GroupsEntitySearchbarViewData;`, `Lcom/linkedin/android/growth/launchpad/LaunchpadArgument;`, `Lcom/linkedin/android/growth/launchpad/LaunchpadCardWithLeftAlignedImageGraySubtitleViewData;`, `Lcom/linkedin/android/growth/launchpad/LaunchpadCardWithLeftAlignedImageViewData;`, `Lcom/linkedin/android/growth/launchpad/LaunchpadCtaViewData;`, `Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToChipViewData;`, `Lcom/linkedin/android/guide/GuideTextMsgViewData;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantDetailsResumeCardViewData;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantDetailsTopCardPresenter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/MediaAttachment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElement;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/LocationFormComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/RepeatableSectionData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupsPlusActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/SalesNavigatorSaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCta;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCtaAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/PresentationStyle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/actionrecommendation/RedirectAction;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/typeahead/TypeaheadType;`. See the model inventory for field types.

<a id="bb85e0a583fc4930"></a>

## sendMessageV2

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/guide/GuideMessageV2RepositoryImpl;->sendMessageV2(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideQueryContextForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideQueryContextForInput;`. See the model inventory for field types.

<a id="4ab023a2e70af636"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuidePromptFetcherRepository$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/paymentslibrary/gpb/lbp/models/LbpGpbPurchaseRequest;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/HandleState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaAssetStatus;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="5a966a6632879de4"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuidePromptPresenter$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/events/home/EventsHomeCardGroupShowMoreOrLessViewData;`, `Lcom/linkedin/android/forms/FormSelectableOptionViewData;`, `Lcom/linkedin/android/groups/dash/managemembers/GroupsDashManageMembershipConfirmationFragment;`, `Lcom/linkedin/android/groups/dash/managemembers/GroupsPreApprovalConditionsItemViewData;`, `Lcom/linkedin/android/growth/launchpad/LaunchpadCardWithSideIllustrationsViewData;`, `Lcom/linkedin/android/guide/GuidePromptViewData;`, `Lcom/linkedin/android/libra/LibraFilterViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/VisibilitySettingButton;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingComponent$PrimaryActionResolutionResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideOnboardingComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuidePrompt;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/DismissedFeedbackReasonType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCta;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/filter/LibraFilterGroupForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a524166`.

<a id="780ea8d0d7e76d50"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/GuideSuggestionPresenter$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/guide/GuideRelationshipActionViewData;`, `Lcom/linkedin/android/guide/entity/GuideEntityObjectCardDefaultViewData;`, `Lcom/linkedin/android/guide/entity/GuideEntityObjectListItemDefaultViewData;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantAutoRateGoodFitFeature;`, `Lcom/linkedin/android/hiring/applicants/JobApplicantItemViewData;`, `Lcom/linkedin/android/hiring/applicants/JobScreeningQuestionsCardViewData;`, `Lcom/linkedin/android/hiring/claimjob/ClaimJobWorkflowBannerViewData;`, `Lcom/linkedin/android/hiring/dashboard/JobCloseJobSurveyPresenter;`, `Lcom/linkedin/android/hiring/jobcreate/JobPostingDescriptionCardViewData;`, `Lcom/linkedin/android/hiring/jobcreate/JobPostingSubmitFeature$JobPostingWrapper;`, `Lcom/linkedin/android/hiring/opento/DraftJob;`, `Lcom/linkedin/android/hiring/opento/EnrollmentWithExistingJobJobItemViewData;`, `Lcom/linkedin/android/hiring/opento/EnrollmentWithProfilePreviewViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/InspireActionParams;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/MagicWandActionParams;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/RelationshipAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/RelationshipActionParams;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideNavigationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingCompanyEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingCompanyUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingFlowEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobStrikePostingIneligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/SalesNavigatorSaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/SalesNavigatorSaveStateForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/SalesNavigatorSaveStateForUpdate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/SalesNavigatorSaveStateForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetContent;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/voyager/api/voyagerIdentityDashSalesNavigatorSaveStates/`, `https://www.linkedin.com/help/linkedin/answer/126284`.

<a id="ef1bf6e73b9db1c8"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/guide/GuideUtils$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideRealtimeAuthResponseV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingPrefill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobLimitSettings;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobLimitValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobLimits;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="e6b2762a7119390f"></a>

## invoke

DEX: `classes2.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/guide/bionic/GuideBionicConversationNetworkStore$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideConversationV2$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideConversationV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideDeletedUrnUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideSyncMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="5d3bb0cf9104ef06"></a>

## findBySyncToken

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/guide/bionic/GuideBionicConversationNetworkStore;->findBySyncToken(Lcom/linkedin/android/bionic/messaging/models/BionicUseCase;Ljava/lang/String;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `syncToken` | `register:v10` | Unknown |

Persisted queries: `voyagerGuideDashBionicConversationV2.2d3bbfabd8fe3b7fc68cbeb3d0562ea3`.
Response fields: `guideDashBionicConversationV2BySync`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideConversationV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideSyncMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="bfb65930e1983cd0"></a>

## get

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/guide/bionic/GuideBionicConversationNetworkStore;->get(Lcom/linkedin/android/bionic/messaging/models/BionicUseCase;Lcom/linkedin/android/pegasus/gen/common/Urn;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `guideConversationV2Urn` | `toString(register:v11)` | Unknown |

Persisted queries: `voyagerGuideDashBionicConversationV2.c01039c74c4984e5f8c743fbe3d46fda`.
Response fields: `guideDashBionicConversationV2ById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideConversationV2;`. See the model inventory for field types.

<a id="37761e93308a75ca"></a>

## getRealtimeAuthorization

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/guide/bionic/GuideBionicMailboxNetworkStore;->getRealtimeAuthorization(Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `intent` | `register:v6` | Unknown |

Persisted queries: `voyagerGuideDashBionicRealtimeAuthV2.f2b0fede42d18d9ab0d6a3d75408627d`.
Response fields: `doGetAuthorizationV2GuideDashBionicRealtimeAuthV2`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideRealtimeAuthResponseV2;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="c64b55e45a713d7c"></a>

## findBySyncToken

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/guide/bionic/GuideBionicMessageNetworkStore;->findBySyncToken(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `syncToken` | `register:v10` | Unknown |
| `conversationUrn` | `register:v9` | Unknown |

Persisted queries: `voyagerGuideDashBionicMessageV2.af0e9714103b3fd3fbb1288a1614fd14`.
Response fields: `guideDashBionicMessageV2BySync`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideMessageV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideSyncMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="144ec851cb756c4f"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/framework/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="ac89f3852306cf91"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/guide/framework/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="d1376b7327b2ed0d"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/graphql/GuideGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerCoachDashGaiRealtimeDecoration.bb7776eace02cec0b2451538a7ff795c`, `voyagerCoachDashHistory.8b73fcbab79bf3c525b412f3cdcab720`, `voyagerCoachDashHistory.fabe1242b6046c41a3279b3eeb6e3611`, `voyagerCoachDashPrompt.8047f04b0b2f5eb1f688592c9516a1e6`, `voyagerCoachDashPrompt.cb023b85356f5be0e9f38f0230e5ace7`, `voyagerGuideDashBionicConversationV2.2d3bbfabd8fe3b7fc68cbeb3d0562ea3`, `voyagerGuideDashBionicConversationV2.c01039c74c4984e5f8c743fbe3d46fda`, `voyagerGuideDashBionicMessageV2.af0e9714103b3fd3fbb1288a1614fd14`, `voyagerGuideDashBionicMessageV2.cd90671ec95e6db09ef57d31fdafc686`, `voyagerGuideDashBionicRealtimeAuthV2.f2b0fede42d18d9ab0d6a3d75408627d`, `voyagerGuideDashFetchPrompts.9bde7b11395e27aa8420e3ff8b060b52`, `voyagerGuideDashMessage.ab33d8e620afb2dbff62e31a4b426c8f`, `voyagerGuideDashMessage.b4ff46e53e15b7af195ba5b0525305b2`, `voyagerGuideDashMessagingMessageDecoration.d23f5e9aa00dfeb10e07561a52f1af8a`, `voyagerGuideDashRealtimeDecoration.bacdd753ce0403faabd398a7ccba417b`, `voyagerIdentityDashSalesNavigatorSaveStates.913cf83da77a44cb72182225cd23173d`, `voyagerOrganizationDashCompanies.0f6f05f6598b9e66cb391562c0329690`.

<a id="a638220ccdbaa218"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/graphql/GuideGraphQLClient;-><init>()V
```


<a id="406863dca80d449f"></a>

## onMenuPopupClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/menu/GuideChatControlMenuPopupOnClickListener;->onMenuPopupClick(Landroid/view/View;Ljava/lang/Object;Lcom/linkedin/android/infra/ui/popupmenu/MenuPopupActionModel;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1655947`.

<a id="c261aa8c7b77e05e"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/utils/GuideViewUtils$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/careers/jobdetail/JobBannerCardFeature$FetchJobBannerCardArguments;`, `Lcom/linkedin/android/events/create/EventFormViewData;`, `Lcom/linkedin/android/events/create/EventOrganizerSuggestionsPresenter;`, `Lcom/linkedin/android/feed/pages/translationsettings/TranslationSettingsBottomSheetFragment;`, `Lcom/linkedin/android/forms/FormGaiTextInputElementViewData;`, `Lcom/linkedin/android/groups/entity/topcard/notifications/GroupsEntityNotificationAutoOptInViewData;`, `Lcom/linkedin/android/growth/onboarding/segments/OnboardingOpenToJobAlertsItemViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/AiSuggestionBarUseCase;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileField;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/search/reusablesearch/actions/SearchMagicWandViewData;`. See the model inventory for field types.

<a id="8b26010b41c9af0c"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/guide/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="075dfd48049f8b8a"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/guide/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
