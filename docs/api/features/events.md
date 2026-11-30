# events: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#d9f860f329cd5588) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String, arg2: java.lang.String |  |
| [<init>](#0611d885f7ab6fae) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: int |  |
| [<init>](#638303460602fdbc) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: java.io.Serializable, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: int |  |
| [<init>](#ada77dffcfe75985) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: java.lang.Object, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: int |  |
| [<init>](#27fc9d4a6a2eeb81) | arg0: com.linkedin.android.careers.company.CompanyRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#68eb9ed4d0dd96a0) | arg0: com.linkedin.android.careers.company.CompanyRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String |  |
| [<init>](#ad637da4e73b3983) | arg0: com.linkedin.android.careers.home.ApplicantProfileRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#6de25deabc504ad4) | arg0: com.linkedin.android.careers.jobalert.JobAlertCreatorRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#683c2163c011d11e) | arg0: com.linkedin.android.careers.jobalert.JobSeekerPreferencesRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#74d84c6367d48b5a) | arg0: com.linkedin.android.careers.jobsearch.jobcollection.JobCollectionAlertRepositoryImpl, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#157f888f46d1b1b7) | arg0: com.linkedin.android.careers.jobsearch.semantic.SemanticSearchRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#0b34740b511a5970) | arg0: com.linkedin.android.conversations.comments.GraphQLPendingCommentsRepositoryImpl, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#f2af8855df0def2a) | arg0: com.linkedin.android.conversations.conversationstarters.ConversationStartersRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn |  |
| [<init>](#f4a38537c42e7c0c) | arg0: com.linkedin.android.conversations.courtesyreminders.CourtesyReminderRepository, arg1: java.lang.String, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#ab2960a8cf17f99c) | arg0: com.linkedin.android.creator.experience.creatormode.CreatorModeFormRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#47e19f71fb459cad) | arg0: com.linkedin.android.creator.experience.dashboard.CreatorDashboardRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#db552bbc217cca97) | arg0: com.linkedin.android.creator.experience.growth.JobseekerRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorexperience.dashboard.PrefilledInfoType, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#3e9b661f151955b8) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.AllowedScope, arg2: java.lang.String |  |
| [<init>](#b2e55ce4d2e86a27) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: com.linkedin.android.careers.jobdetail.DataResourceUtils$RequestProvider, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#3c6a4337dbb3ac88) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SocialActivityCounts |  |
| [<init>](#dfb7cac6a22001e6) | arg0: com.linkedin.android.events.EventOrganizerRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#16194e8348dfd9b7) | arg0: com.linkedin.android.events.ProfessionalEventCreationFormRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#8f6ac7250e221446) | arg0: com.linkedin.android.feed.framework.repo.reaction.SuperLikeStatusRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#202135fb7b19fa43) | arg0: com.linkedin.android.groups.dash.entity.GroupsDashRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: java.lang.String |  |
| [<init>](#d410fa01d6ac7e84) | arg0: java.lang.String, arg1: com.linkedin.android.events.EventsCardGroupRepositoryImpl, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#44df0878d6d801ba) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.contentcreation.Occasion, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#dd3875d3c89d4a22) |  | FEED_SOCIAL_DASH_SOCIAL_DETAILS, JOBS_HOME_FEED, PROFESSIONAL_EVENT_DASH_ORGANIZERS, voyagerCreatorexperienceDashJobSeekerPrefilledInfo.51ad9460b5256210c9e027d8b1363b7e, voyagerEventsDashEventsCardGroupResource.4a0418a4c9ad7b6591029a2315a09cef, voyagerEventsDashProfessionalEventCreationFormResource.a8910f39da47f51ff5f8901cf6eed349, voyagerEventsDashProfessionalEventLeadGenFormTemplates.f3791edabac5994e64fa1cd17aae54f2, voyagerEventsDashProfessionalEvents.b31b24798ec665fa9ce3ecd5edaa3cc2, voyagerFeedDashCelebration.88d2a02cf5650c2f889c7f1bb0ff5adb, voyagerFeedDashCommentPreSubmitFriction.479413b910819c6e275e9c8318045f60, voyagerFeedDashConversationStarters.d017a6bb10ddb3992c90fce915bbcea0, voyagerFeedDashCourtesyReminder.2c65399ae69e2e3ece4333a89f310397, voyagerFeedDashCreatorExperienceDashboard.4f9cfd5fe8fc83e093818bf88b5c8517, voyagerFeedDashFrameworksMiniUpdates.2788989bfbf2f445319182f99b47b6cc, voyagerFeedDashPremiumSuperLikeStatus.ebbbd4b93e09d40cefe2cde0abf5686f, voyagerGroupsDashGroupsPlus.df4a4b3c4233bb9f9f532e4313416434, voyagerJobsDashJobAlerts.c059156ea2ecc4dd8cbfd324f9bf2987, voyagerJobsDashJobCollectionSubscriptions.6f0a46897644b3ade50a6077cd99436b, voyagerJobsDashJobSeekerTakeover.19168c8b7f03977bb0df263a9bb23d5e, voyagerJobsDashLaunchpadSuccessStateVideo.7dc36495fcb84cc14200bc31ba8b4a39, voyagerJobsDashPromotedEntityTargetingDetails.780c37650978f0076f0df7355cf90177, voyagerOnboardingDashMemberHandles.588d024ef5cab05a306a46a16bfc7dbb, voyagerTalentbrandDashCompanyInterestFeed.8db31c8508e25f8cbe7331d77bf087cc |
| [enableDevTools](#3675374fe64da9fa) |  |  |
| [fetchLeadGenFormRequestData](#a0cdefacc6b2164e) | arg0: java.lang.String |  |
| [fetchProfessionalEventByEventIdentifier$default](#7f09852a4035cf50) | arg0: com.linkedin.android.events.EventsRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.architecture.clearable.ClearableRegistry, arg5: java.util.Set, arg6: int |  |
| [<init>](#aedf99c50caa9bff) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String, arg4: boolean, arg5: boolean, arg6: org.json.JSONObject, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: java.lang.String, arg9: com.linkedin.android.events.EventsRepositoryImpl, arg10: com.linkedin.android.infra.data.FlagshipDataManager, arg11: java.lang.String |  |
| [getDataManagerRequest](#71baba0b30af6adf) |  | PROFESSIONAL_EVENTS_DASH |
| [fetchLiveEvent](#39db36e13a8c4e33) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.architecture.clearable.ClearableRegistry, arg4: java.util.Set |  |
| [fetchProfessionalEventByEventIdentifier](#c2c24b6bb6b48afd) | arg0: java.lang.String, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.architecture.clearable.ClearableRegistry, arg4: java.util.Set, arg5: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [getEventByPostSlugQuery](#15234eadb6be6114) | arg0: java.lang.String | voyagerEventsDashProfessionalEvents.7b3d7c008b15a73aa593febd26e5fb1e |
| [getEventByUgcPostQuery](#d84796d64cec5785) | arg0: java.lang.String | voyagerEventsDashProfessionalEvents.82ab5ddc6b07606dc4cbfc4a989c87b3 |
| [getLiveUpdateByUrnQuery](#babfa3c83f61eb4e) | arg0: java.lang.String, arg1: java.lang.String | liveVideoVoyagerFeedDashLiveUpdates.5e8e27de7d3e957324f1e7e3ed15feb3 |
| [updateViewerState](#a84f4d33d3c1c659) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.scheduledcontent.ScheduledContentViewerState, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.scheduledcontent.ScheduledContentViewerState, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.util.Set |  |
| [onChanged](#67c79f2f039eed23) | arg0: java.lang.Object | PROFILE_DASH |
| [onChanged](#08aa6a357d369d72) | arg0: java.lang.Object |  |
| [onClick](#b27485a4976f255f) | arg0: android.view.View |  |
| [onLoadWithArgument](#aeccdca638198e3e) | arg0: java.lang.Object |  |
| [onBind](#9fe9b75215b0d445) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onClick](#fc16310dde2ec303) | arg0: android.view.View |  |
| [<init>](#876c288bc5f702c8) | arg0: com.linkedin.android.infra.transformer.ErrorPageTransformer, arg1: com.linkedin.android.media.framework.repository.MediaIngestionRepository, arg2: com.linkedin.android.eventsdash.create.LoadEditEventFormTransformer, arg3: com.linkedin.android.infra.feature.NavigationResponseStore, arg4: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg5: com.linkedin.android.eventsdash.create.SaveEventTransformer, arg6: com.linkedin.android.sharing.framework.DetourDataManager, arg7: com.linkedin.android.infra.CachedModelStore, arg8: java.lang.String, arg9: com.linkedin.android.litrackinglib.metric.Tracker, arg10: com.linkedin.android.eventsdash.create.utils.EventFormCreateUtils, arg11: com.linkedin.android.eventsdash.shared.EventStatusDashUtil, arg12: com.linkedin.android.typeahead.TypeaheadRepository, arg13: com.linkedin.android.events.ProfessionalEventCreationFormRepository, arg14: com.linkedin.android.events.EventsRepository, arg15: com.linkedin.android.rumclient.RumSessionProvider, arg16: com.linkedin.android.events.EventOrganizerRepository, arg17: com.linkedin.android.events.create.EventOrganizerSuggestionsTransformer, arg18: com.linkedin.android.infra.lix.LixHelper |  |
| [saveEvent](#492c9deced9597c1) | arg0: com.linkedin.android.events.create.EventFormViewData |  |
| [invoke](#a7533cb54678f8a4) | arg0: java.lang.Object |  |
| [invoke](#fc3563855f8d5a78) |  |  |
| [handleEventRoleInvitation](#0d2c1ec77b26a0af) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: boolean, arg2: com.linkedin.android.events.detailpage.EventsDetailPageFeature |  |
| [onViewCreated](#e7fa9e73733ba6f8) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [invoke](#c066dfcb4a35bf7c) | arg0: java.lang.Object |  |
| [onBind](#6ea58a1c3134bb6c) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [createNewEvent](#335cca7e043e904c) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.events.ProfessionalEvent, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String, arg4: java.lang.String, arg5: androidx.lifecycle.MutableLiveData, arg6: org.json.JSONObject |  |
| [invoke](#45bb8c7af5db678a) | arg0: java.lang.Object |  |
| [onViewCreated](#384be4ece8b49650) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#3ccd0ee1b6009b17) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.events.EventAttendeesRepository, arg3: com.linkedin.android.events.entity.attendee.EventsAttendeeCohortTransformer |  |
| [onViewCreated](#9947aff70f5f4e4d) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#2b104b771f5a7c8d) | arg0: android.os.Bundle, arg1: com.linkedin.android.feed.framework.update.UpdateTransformer$Factory, arg2: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg3: com.linkedin.android.rumclient.RumSessionProvider, arg4: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg5: java.lang.String, arg6: com.linkedin.android.conversations.socialdetail.SocialDetailRepository |  |
| [newTransformationConfig](#d883cdbecb70dab9) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.feed.framework.update.UpdateViewDataProvider, arg2: com.linkedin.android.architecture.feature.FeatureViewModel |  |
| [<clinit>](#98e72e84384a9031) |  | voyagerEventsDashEventsCardGroupResource.3d383ae89b20ca70e2d2be812ca807f9, voyagerEventsDashEventsCardGroupResource.4a0418a4c9ad7b6591029a2315a09cef, voyagerEventsDashProfessionalEventCreationFormResource.a8910f39da47f51ff5f8901cf6eed349, voyagerEventsDashProfessionalEventLeadGenFormTemplates.f3791edabac5994e64fa1cd17aae54f2, voyagerEventsDashProfessionalEventOrganizers.2fb5817dad21a9344d5f69cbef2394ec, voyagerEventsDashProfessionalEventOrganizers.654c3370161f59945fe46f1d5291194a, voyagerEventsDashProfessionalEvents.01d1051276d5e1610e9055123de0f6e3, voyagerEventsDashProfessionalEvents.513eae41f6275913b166ae6c247d1dfd, voyagerEventsDashProfessionalEvents.7b3d7c008b15a73aa593febd26e5fb1e, voyagerEventsDashProfessionalEvents.82ab5ddc6b07606dc4cbfc4a989c87b3, voyagerEventsDashProfessionalEvents.957dc7107db495e37b81cb8e6938b4dc, voyagerEventsDashProfessionalEvents.b31b24798ec665fa9ce3ecd5edaa3cc2, voyagerSearchDashClusters.75dbd5da79fac1fdb90d4a49fdbb14c9 |
| [<init>](#900ca53c0cda3417) |  |  |
| [fetchEventByUpdateUrn](#f35e573c0504e09d) | arg0: java.lang.String | voyagerEventsDashProfessionalEvents.513eae41f6275913b166ae6c247d1dfd |
| [fetchProfessionalEventsByEventIdentifier](#b78293133d7a65b7) | arg0: java.lang.String | voyagerEventsDashProfessionalEvents.1ca0d89943d2bf0ff0bf5b24ae768b0e |
| [onViewCreated](#d55ca51831917571) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#df7f68b62b80f710) | arg0: com.linkedin.android.infra.transformer.ErrorPageTransformer, arg1: com.linkedin.android.events.manage.EventInvitedMemberTransformer, arg2: com.linkedin.android.mynetwork.InvitationsDashRepository, arg3: com.linkedin.android.mynetwork.invitations.InvitationActionManager, arg4: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg5: java.lang.String, arg6: com.linkedin.android.events.EventsRepository, arg7: com.linkedin.android.rumclient.RumSessionProvider, arg8: com.linkedin.android.events.manage.EventStatusDetailsTransformer |  |
| [<init>](#107854d1d48a2657) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.events.EventsManageParticipantsRepository, arg3: com.linkedin.android.events.manage.EventsManageParticipantTransformer, arg4: com.linkedin.android.events.EventsViewerStateRepository, arg5: com.linkedin.android.infra.transformer.ErrorPageTransformer, arg6: com.linkedin.android.litrackinglib.metric.Tracker, arg7: com.linkedin.android.infra.network.I18NManager, arg8: com.linkedin.android.rumclient.RumSessionProvider, arg9: android.os.Bundle |  |
| [onServiceConnected](#5faf614dd1fbdc3d) | arg0: com.linkedin.android.events.mediaplayback.MediaBackgroundPlaybackService |  |
| [getErrorMessage](#6855d592a50d687b) | arg0: java.lang.Throwable, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: com.linkedin.android.infra.network.I18NManager |  |
| [isValidPrivacyPolicyUrl](#618a4a36c41fa356) | arg0: java.lang.String |  |
| [<clinit>](#542d1fc4cd214cfe) |  |  |
| [getDataBinder](#d831620d854b4480) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#9449ed4375bf69d5) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |
| [<clinit>](#e2e3e3b27c020897) |  |  |
| [getDataBinder](#a5fd2f1580a366b8) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="d9f860f329cd5588"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EditDateTimeBundleBuilder;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="0611d885f7ab6fae"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="638303460602fdbc"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Ljava/io/Serializable;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="ada77dffcfe75985"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Ljava/lang/Object;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="27fc9d4a6a2eeb81"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/careers/company/CompanyRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="68eb9ed4d0dd96a0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/careers/company/CompanyRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="ad637da4e73b3983"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/careers/home/ApplicantProfileRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="6de25deabc504ad4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/careers/jobalert/JobAlertCreatorRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="683c2163c011d11e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/careers/jobalert/JobSeekerPreferencesRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="74d84c6367d48b5a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/careers/jobsearch/jobcollection/JobCollectionAlertRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="157f888f46d1b1b7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/careers/jobsearch/semantic/SemanticSearchRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="0b34740b511a5970"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/conversations/comments/GraphQLPendingCommentsRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="f2af8855df0def2a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/conversations/conversationstarters/ConversationStartersRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```


<a id="f4a38537c42e7c0c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/conversations/courtesyreminders/CourtesyReminderRepository;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="ab2960a8cf17f99c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/creator/experience/creatormode/CreatorModeFormRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="47e19f71fb459cad"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/creator/experience/dashboard/CreatorDashboardRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="db552bbc217cca97"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/creator/experience/growth/JobseekerRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorexperience/dashboard/PrefilledInfoType;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="3e9b661f151955b8"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope;Ljava/lang/String;)V
```


<a id="b2e55ce4d2e86a27"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/careers/jobdetail/DataResourceUtils$RequestProvider;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="3c6a4337dbb3ac88"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;)V
```


<a id="dfb7cac6a22001e6"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/events/EventOrganizerRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="16194e8348dfd9b7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/events/ProfessionalEventCreationFormRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="8f6ac7250e221446"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/feed/framework/repo/reaction/SuperLikeStatusRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="202135fb7b19fa43"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="d410fa01d6ac7e84"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/events/EventsCardGroupRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="44df0878d6d801ba"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/Occasion;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="dd3875d3c89d4a22"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/events/EventOrganizerRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `groupURN` | `register:v8` | Unknown |
| `entity` | `generateRequestBuilder(field:Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;->groupsGraphQLClient Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;,m(field:Lcom/linkedin/android/groups/dash/entity/GroupsDashRepositoryImpl;->groupsGraphQLClient Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;,voyagerGroupsDashGroupsPlus.df4a4b3c4233bb9f9f532e4313416434,GroupsPlus` | Unknown |
| `miniUpdateUrns` | `generateRequestBuilder(field:Lcom/linkedin/android/feed/framework/repo/reaction/SuperLikeStatusRepository;->graphQLClient Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;,m(field:Lcom/linkedin/android/feed/framework/repo/reaction/SuperLikeStatusRepository;->graphQLClient Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;,voyagerFeedDashPremiumSuperLike` | Unknown |
| `companyUrn` | `toString(field:Lcom/linkedin/android/events/ProfessionalEventCreationFormRepository;->pemTracker Lcom/linkedin/android/pem/PemTracker;)` | Unknown |
| `eventId` | `generateRequestBuilder(field:Lcom/linkedin/android/events/EventsLeadGenFormRepository;->graphQLClient Lcom/linkedin/android/events/graphql/EventsGraphQLClient;,new:Lcom/linkedin/graphql/client/Query;.setQueryName(LeadGenFormTemplatesByCompany))` | Unknown |
| `prefilledInfoType` | `register:v9` | Unknown |
| `text` | `createPageInstanceHeader(register:v8)` | Unknown |
| `socialDetailUrn` | `toString(register:v8)` | Unknown |
| `takeoverTypes` | `singletonList(new:Lcom/linkedin/android/pegasus/gen/common/JsonModel;)` | Unknown |
| `primary` | `field:Ljava/lang/Boolean;->FALSE Ljava/lang/Boolean;` | Unknown |
| `state` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/HandleState;->CONFIRMED Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/HandleState;` | Unknown |
| `type` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/HandleType;->EMAIL Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/HandleType;` | Unknown |
| `talentMarketplacePromotedEntityUrn` | `organizationFullCompaniesById(field:Lcom/linkedin/android/careers/company/CompanyRepository;->pagesGraphQLClient Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;,companyIdToDashUrn(register:v8))` | Unknown |

Central routes: `FEED_SOCIAL_DASH_SOCIAL_DETAILS`, `JOBS_HOME_FEED`, `PROFESSIONAL_EVENT_DASH_ORGANIZERS`.
Persisted queries: `voyagerCreatorexperienceDashJobSeekerPrefilledInfo.51ad9460b5256210c9e027d8b1363b7e`, `voyagerEventsDashEventsCardGroupResource.4a0418a4c9ad7b6591029a2315a09cef`, `voyagerEventsDashProfessionalEventCreationFormResource.a8910f39da47f51ff5f8901cf6eed349`, `voyagerEventsDashProfessionalEventLeadGenFormTemplates.f3791edabac5994e64fa1cd17aae54f2`, `voyagerEventsDashProfessionalEvents.b31b24798ec665fa9ce3ecd5edaa3cc2`, `voyagerFeedDashCelebration.88d2a02cf5650c2f889c7f1bb0ff5adb`, `voyagerFeedDashCommentPreSubmitFriction.479413b910819c6e275e9c8318045f60`, `voyagerFeedDashConversationStarters.d017a6bb10ddb3992c90fce915bbcea0`, `voyagerFeedDashCourtesyReminder.2c65399ae69e2e3ece4333a89f310397`, `voyagerFeedDashCreatorExperienceDashboard.4f9cfd5fe8fc83e093818bf88b5c8517`, `voyagerFeedDashFrameworksMiniUpdates.2788989bfbf2f445319182f99b47b6cc`, `voyagerFeedDashPremiumSuperLikeStatus.ebbbd4b93e09d40cefe2cde0abf5686f`, `voyagerGroupsDashGroupsPlus.df4a4b3c4233bb9f9f532e4313416434`, `voyagerJobsDashJobAlerts.c059156ea2ecc4dd8cbfd324f9bf2987`, `voyagerJobsDashJobCollectionSubscriptions.6f0a46897644b3ade50a6077cd99436b`, `voyagerJobsDashJobSeekerTakeover.19168c8b7f03977bb0df263a9bb23d5e`, `voyagerJobsDashLaunchpadSuccessStateVideo.7dc36495fcb84cc14200bc31ba8b4a39`, `voyagerJobsDashPromotedEntityTargetingDetails.780c37650978f0076f0df7355cf90177`, `voyagerOnboardingDashMemberHandles.588d024ef5cab05a306a46a16bfc7dbb`, `voyagerTalentbrandDashCompanyInterestFeed.8db31c8508e25f8cbe7331d77bf087cc`.
Response fields: `createFeedDashCelebration`, `doGeneratePrefilledInfoWithCompanySelectionCreatorexperienceDashJobSeekerPrefilledInfo`, `eventsDashEventsCardGroupResourceAll`, `eventsDashProfessionalEventCreationFormResourceByMember`, `eventsDashProfessionalEventLeadGenFormTemplatesByCompany`, `eventsDashProfessionalEventsByEventIdentifier`, `feedDashCommentPreSubmitFrictionByPreSubmitFrictions`, `feedDashConversationStartersBySocialDetail`, `feedDashCourtesyReminderByCourtesyReminder`, `feedDashCreatorExperienceDashboard`, `feedDashPremiumSuperLikeStatus`, `groupsDashGroupsPlusById`, `jobsDashJobAlertsAll`, `jobsDashJobCollectionSubscriptionsAll`, `jobsDashJobSeekerTakeoverByTakeoverTypes`, `jobsDashLaunchpadSuccessStateVideo`, `jobsDashPromotedEntityTargetingDetailsById`, `onboardingDashMemberHandlesByCriteria`, `talentbrandDashCompanyInterestFeedAll`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorexperience/dashboard/CreatorDashboard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorexperience/dashboard/JobSeekerPrefilledInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/EventsCardGroup;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventCreationForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventLeadGenFormTemplate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizer;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/conversationstarter/ConversationStartersComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/courtesyreminder/CourtesyReminderModal;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/conversations/CommentPreSubmitFriction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupsPlus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/opento/audiencebuilder/AudienceBuilderForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobAlert;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobCollectionSubscription;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobSeekerTakeover;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobsMatchingOrigin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/LaunchpadSuccessStateVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/JobSearchType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/talentmarketplace/PromotedEntityTargetingDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/HandleState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/HandleType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/MemberHandle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/feed/SuperLikeStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/CompanyInterestModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/CompanyInterestPageMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="3675374fe64da9fa"></a>

## enableDevTools

DEX: `classes3.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/events/EventsDevSettingsFragment;->enableDevTools()Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/Urn;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/events/buildwealthwithnoobligationtose6845721729956925440/`.

<a id="a0cdefacc6b2164e"></a>

## fetchLeadGenFormRequestData

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/events/EventsLeadGenFormRepository;->fetchLeadGenFormRequestData(Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="7f09852a4035cf50"></a>

## fetchProfessionalEventByEventIdentifier$default

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/events/EventsRepository;->fetchProfessionalEventByEventIdentifier$default(Lcom/linkedin/android/events/EventsRepository;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Ljava/util/Set;I)Landroidx/lifecycle/LiveData;
```


<a id="aedf99c50caa9bff"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/EventsRepositoryImpl$partialUpdateEvent$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;ZZLorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/events/EventsRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="71baba0b30af6adf"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/events/EventsRepositoryImpl$partialUpdateEvent$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PROFESSIONAL_EVENTS_DASH`.
Model declarations: `Lcom/linkedin/android/events/EventsRepositoryImpl$partialUpdateEvent$1;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="39db36e13a8c4e33"></a>

## fetchLiveEvent

DEX: `classes3.dex`. Return: `com.linkedin.android.events.EventAggregateResponseConsistentData`.

```text
Lcom/linkedin/android/events/EventsRepositoryImpl;->fetchLiveEvent(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Ljava/util/Set;)Lcom/linkedin/android/events/EventAggregateResponseConsistentData;
```


<a id="c2c24b6bb6b48afd"></a>

## fetchProfessionalEventByEventIdentifier

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/events/EventsRepositoryImpl;->fetchProfessionalEventByEventIdentifier(Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Ljava/util/Set;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Landroidx/lifecycle/LiveData;
```


<a id="15234eadb6be6114"></a>

## getEventByPostSlugQuery

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/events/EventsRepositoryImpl;->getEventByPostSlugQuery(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `slug` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerEventsDashProfessionalEvents.7b3d7c008b15a73aa593febd26e5fb1e`.
Response fields: `eventsDashProfessionalEventsByPostSlug`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="d84796d64cec5785"></a>

## getEventByUgcPostQuery

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/events/EventsRepositoryImpl;->getEventByUgcPostQuery(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `ugcPostUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerEventsDashProfessionalEvents.82ab5ddc6b07606dc4cbfc4a989c87b3`.
Response fields: `eventsDashProfessionalEventsByUgcPost`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="babfa3c83f61eb4e"></a>

## getLiveUpdateByUrnQuery

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/events/EventsRepositoryImpl;->getLiveUpdateByUrnQuery(Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entityUrn` | `parameter:arg0` | Unknown |
| `originTrackingId` | `register:v4` | Unknown |

Persisted queries: `liveVideoVoyagerFeedDashLiveUpdates.5e8e27de7d3e957324f1e7e3ed15feb3`.
Response fields: `feedDashLiveUpdatesByUrn`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="a84f4d33d3c1c659"></a>

## updateViewerState

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/events/EventsViewerStateRepositoryImpl;->updateViewerState(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerState;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerState;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;)Landroidx/lifecycle/LiveData;
```


<a id="67c79f2f039eed23"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/create/EventFormFragment$$ExternalSyntheticLambda6;->onChanged(Ljava/lang/Object;)V
```

Central routes: `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileGeoLocation;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/batch/BatchGet;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/profile/VersionTag;`. See the model inventory for field types.

<a id="08aa6a357d369d72"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/create/EventFormPresenter$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/events/create/EventFormViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizer;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventOrganizerPreDashUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`. See the model inventory for field types.

<a id="b27485a4976f255f"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/create/EventFormPresenter$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/131647`, `https://www.linkedin.com/legal/l/events-terms`.

<a id="aeccdca638198e3e"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/events/create/EventFormViewModel$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/careers/coachresumejdp/CoachResumeJdpUpsellCardFeature$UpsellArguments;`, `Lcom/linkedin/android/careers/fitlevel/FitLevelFeature$FitLevelArguments;`, `Lcom/linkedin/android/careers/jobdetail/JobDetailsHowYouFitCardFeature$HowYouFitArguments;`, `Lcom/linkedin/android/careers/postapply/PostApplyHubArgument;`, `Lcom/linkedin/android/conversations/comments/CommentsFeature$CommentsFetchArgument;`, `Lcom/linkedin/android/conversations/comments/InternalCommentsFetchArgument;`, `Lcom/linkedin/android/conversations/socialdetail/SocialDetailArgument;`, `Lcom/linkedin/android/conversations/updatedetail/UpdateArgument;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/jobdetails/CardSectionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/postapply/PostApplyScreenContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/JobSearchLocationForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/JobSearchQueryForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchQueryForInput$Builder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="9fe9b75215b0d445"></a>

## onBind

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/create/EventLeadGenFormSettingsPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```


<a id="fc16310dde2ec303"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/create/EventLegacyFormEditPresenter$3;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/122358`.

<a id="876c288bc5f702c8"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/create/feature/EventFormFeature;-><init>(Lcom/linkedin/android/infra/transformer/ErrorPageTransformer;Lcom/linkedin/android/media/framework/repository/MediaIngestionRepository;Lcom/linkedin/android/eventsdash/create/LoadEditEventFormTransformer;Lcom/linkedin/android/infra/feature/NavigationResponseStore;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/eventsdash/create/SaveEventTransformer;Lcom/linkedin/android/sharing/framework/DetourDataManager;Lcom/linkedin/android/infra/CachedModelStore;Ljava/lang/String;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/eventsdash/create/utils/EventFormCreateUtils;Lcom/linkedin/android/eventsdash/shared/EventStatusDashUtil;Lcom/linkedin/android/typeahead/TypeaheadRepository;Lcom/linkedin/android/events/ProfessionalEventCreationFormRepository;Lcom/linkedin/android/events/EventsRepository;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/events/EventOrganizerRepository;Lcom/linkedin/android/events/create/EventOrganizerSuggestionsTransformer;Lcom/linkedin/android/infra/lix/LixHelper;)V
```


<a id="492c9deced9597c1"></a>

## saveEvent

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/create/feature/EventFormFeature;->saveEvent(Lcom/linkedin/android/events/create/EventFormViewData;)V
```

Model declarations: `Lcom/linkedin/android/events/create/EventFormViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`. See the model inventory for field types.

<a id="a7533cb54678f8a4"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/events/detailpage/EventsActionButtonComponentPresenter$$ExternalSyntheticLambda7;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`. See the model inventory for field types.

<a id="fc3563855f8d5a78"></a>

## invoke

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/events/detailpage/EventsActionButtonComponentPresenter$$ExternalSyntheticLambda9;->invoke()Ljava/lang/Object;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a550333`.

<a id="0d2c1ec77b26a0af"></a>

## handleEventRoleInvitation

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/detailpage/EventsActionButtonComponentPresenter;->handleEventRoleInvitation(Lcom/linkedin/android/pegasus/gen/common/Urn;ZLcom/linkedin/android/events/detailpage/EventsDetailPageFeature;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventRoleAssignmentState;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="e7fa9e73733ba6f8"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/detailpage/EventsDescriptionBottomSheetFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="c066dfcb4a35bf7c"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/events/detailpage/EventsDetailPageFragment$$ExternalSyntheticLambda7;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/draft/CommentDraftData;`, `Lcom/linkedin/android/creator/experience/dashboard/CreatorDashboardProfileTopicItemViewData;`, `Lcom/linkedin/android/events/detailpage/EventsActionButtonComponentViewData;`, `Lcom/linkedin/android/events/detailpage/EventsDetailPageHeaderViewData;`, `Lcom/linkedin/android/feed/pages/main/sort/MainFeedSortOrderUtil;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/semaphore/ContentSource;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventLeadGenFormTemplate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Hashtag;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/dynamicpolls/DynamicPollCurrentQuestion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/CelebrationTemplate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/ArticleSegment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/mypreferences/m/settings/preferred-view`.

<a id="6ea58a1c3134bb6c"></a>

## onBind

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/detailpage/EventsDetailPageHeaderPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```


<a id="335cca7e043e904c"></a>

## createNewEvent

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/detour/EventsDetourManagerLegacy;->createNewEvent(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;Landroidx/lifecycle/MutableLiveData;Lorg/json/JSONObject;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent$Builder;`. See the model inventory for field types.

<a id="45bb8c7af5db678a"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/events/entity/EventsLeadGenFormEntryFragment$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`. See the model inventory for field types.

<a id="384be4ece8b49650"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/entity/EventsRsvpFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/events/entity/EventsRsvpFeature;`. See the model inventory for field types.

<a id="3ccd0ee1b6009b17"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/entity/attendee/EventsAttendeeCohortFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/events/EventAttendeesRepository;Lcom/linkedin/android/events/entity/attendee/EventsAttendeeCohortTransformer;)V
```


<a id="9947aff70f5f4e4d"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/entity/comments/EventsCommentsFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="2b104b771f5a7c8d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/entity/comments/EventsFeedComponentFeature;-><init>(Landroid/os/Bundle;Lcom/linkedin/android/feed/framework/update/UpdateTransformer$Factory;Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepository;)V
```


<a id="d883cdbecb70dab9"></a>

## newTransformationConfig

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig`.

```text
Lcom/linkedin/android/events/entity/comments/EventsFeedComponentTransformationConfigFactory;->newTransformationConfig(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/feed/framework/update/UpdateViewDataProvider;Lcom/linkedin/android/architecture/feature/FeatureViewModel;)Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;
```


<a id="98e72e84384a9031"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/graphql/EventsGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerEventsDashEventsCardGroupResource.3d383ae89b20ca70e2d2be812ca807f9`, `voyagerEventsDashEventsCardGroupResource.4a0418a4c9ad7b6591029a2315a09cef`, `voyagerEventsDashProfessionalEventCreationFormResource.a8910f39da47f51ff5f8901cf6eed349`, `voyagerEventsDashProfessionalEventLeadGenFormTemplates.f3791edabac5994e64fa1cd17aae54f2`, `voyagerEventsDashProfessionalEventOrganizers.2fb5817dad21a9344d5f69cbef2394ec`, `voyagerEventsDashProfessionalEventOrganizers.654c3370161f59945fe46f1d5291194a`, `voyagerEventsDashProfessionalEvents.01d1051276d5e1610e9055123de0f6e3`, `voyagerEventsDashProfessionalEvents.513eae41f6275913b166ae6c247d1dfd`, `voyagerEventsDashProfessionalEvents.7b3d7c008b15a73aa593febd26e5fb1e`, `voyagerEventsDashProfessionalEvents.82ab5ddc6b07606dc4cbfc4a989c87b3`, `voyagerEventsDashProfessionalEvents.957dc7107db495e37b81cb8e6938b4dc`, `voyagerEventsDashProfessionalEvents.b31b24798ec665fa9ce3ecd5edaa3cc2`, `voyagerSearchDashClusters.75dbd5da79fac1fdb90d4a49fdbb14c9`.

<a id="900ca53c0cda3417"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/graphql/EventsGraphQLClient;-><init>()V
```


<a id="f35e573c0504e09d"></a>

## fetchEventByUpdateUrn

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/events/graphql/EventsGraphQLClient;->fetchEventByUpdateUrn(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `updateUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerEventsDashProfessionalEvents.513eae41f6275913b166ae6c247d1dfd`.
Response fields: `eventsDashProfessionalEventsByUpdate`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="b78293133d7a65b7"></a>

## fetchProfessionalEventsByEventIdentifier

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/events/graphql/EventsGraphQLClient;->fetchProfessionalEventsByEventIdentifier(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `eventIdentifier` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerEventsDashProfessionalEvents.1ca0d89943d2bf0ff0bf5b24ae768b0e`.
Response fields: `eventsDashProfessionalEventsByEventIdentifier`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="d55ca51831917571"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/home/EventsHomePageFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="df7f68b62b80f710"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/manage/feature/EventManageInvitedFeature;-><init>(Lcom/linkedin/android/infra/transformer/ErrorPageTransformer;Lcom/linkedin/android/events/manage/EventInvitedMemberTransformer;Lcom/linkedin/android/mynetwork/InvitationsDashRepository;Lcom/linkedin/android/mynetwork/invitations/InvitationActionManager;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/events/EventsRepository;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/events/manage/EventStatusDetailsTransformer;)V
```


<a id="107854d1d48a2657"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/manage/feature/EventsManageParticipantsFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/events/EventsManageParticipantsRepository;Lcom/linkedin/android/events/manage/EventsManageParticipantTransformer;Lcom/linkedin/android/events/EventsViewerStateRepository;Lcom/linkedin/android/infra/transformer/ErrorPageTransformer;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/rumclient/RumSessionProvider;Landroid/os/Bundle;)V
```


<a id="5faf614dd1fbdc3d"></a>

## onServiceConnected

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/minibar/MiniBarManagerImpl;->onServiceConnected(Lcom/linkedin/android/events/mediaplayback/MediaBackgroundPlaybackService;)V
```


<a id="6855d592a50d687b"></a>

## getErrorMessage

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/events/utils/EventsCustomErrorUtils;->getErrorMessage(Ljava/lang/Throwable;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/network/I18NManager;)Ljava/lang/String;
```


<a id="618a4a36c41fa356"></a>

## isValidPrivacyPolicyUrl

DEX: `classes3.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/events/utils/EventsUrlUtils;->isValidPrivacyPolicyUrl(Ljava/lang/String;)Z
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="542d1fc4cd214cfe"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="d831620d854b4480"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/events/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="9449ed4375bf69d5"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/events/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="e2e3e3b27c020897"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/events/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="a5fd2f1580a366b8"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/events/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
