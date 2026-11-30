# mynetwork: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onClick](#019894c69ca7a5cb) | arg0: android.view.View |  |
| [invoke](#5c31bd7a062d7864) |  |  |
| [invoke](#9c68fdb3e75d77ed) | arg0: java.lang.Object |  |
| [onViewCreated](#4a0e5036255a4587) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [invoke](#fb445c33ab896c7a) | arg0: java.lang.Object |  |
| [onLoadWithArgument](#5c32fd14780c1f1f) | arg0: java.lang.Object |  |
| [attachViewData](#960fd5190063d98a) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [onLoadWithArgument](#e728e3f78c1c507d) | arg0: java.lang.Object |  |
| [<init>](#567a15fbf8ad9319) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: org.json.JSONObject |  |
| [getDataManagerRequest](#7d195be6d216b2d9) |  | CONNECTIONS_DASH |
| [onViewCreated](#ee205dede9c61cf9) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [attachViewData](#9518debcdfa8dd79) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [onClick](#e1c8e6634509b682) | arg0: android.view.View |  |
| [onClick](#a90fcd3f22e96a5d) | arg0: android.view.View |  |
| [getCardClickListener](#48fb1657bbbc6f59) | arg0: com.linkedin.android.mynetwork.discovery.DiscoveryCardViewData, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.infra.navigation.NavigationController, arg3: com.linkedin.android.mynetwork.shared.DiscoveryEntitiesFeature, arg4: com.linkedin.android.architecture.feature.FeatureViewModel |  |
| [getCohortFinderSeeAllRoute](#3ca31e039cae4e36) | arg0: int, arg1: int, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String | RELATIONSHIPS_DASH_DISCOVERY |
| [getUseCaseFinderSeeAllRoute](#7c5a6350242d090a) | arg0: int, arg1: int, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String | RELATIONSHIPS_DASH_DISCOVERY |
| [getRequestForPage](#4436b81036e1e431) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [getRequestForPage](#8b28350bdd2d41d8) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [discoverySeeAllRoute](#0ee9e660f8fe5138) | arg0: java.lang.String, arg1: int, arg2: java.lang.String, arg3: int, arg4: java.lang.String | RELATIONSHIPS_DISCOVERY |
| [peopleProfileFollowsSeeAllRoute](#4ecd2ebb86de6661) | arg0: java.lang.String, arg1: int, arg2: int, arg3: java.lang.String | RELATIONSHIPS_DISCOVERY |
| [<clinit>](#94d27f6617b43a84) |  | voyagerContactsDashDeviceUploadedContacts.90efc8aabafc3e02c274f9457c58e2d0, voyagerIdentityDashProfiles.df8797a5329e7b47a1b95dc6a11ed424, voyagerRelationshipsDashCustomInviteComposeView.f24aabf015c1d32204ca25f61b355877, voyagerRelationshipsDashDiscoverySections.82bea624396a0aedda9d818ff7554a2a, voyagerRelationshipsDashGenericInvitationFacets.bcf7fd6ab6da9da38294e2bda5cdb4c7, voyagerRelationshipsDashGenericInvitationFacets.f5e2780d7467919388c8d47af6fa1ab6, voyagerRelationshipsDashInvitationViews.48949225027e0a85d063176777f08e7f, voyagerRelationshipsDashInvitations.dfda5c3d4c0b04063d8586008ead861f, voyagerRelationshipsDashInvitationsSummary.c6a67bca4266e90bcf7312a887c031cd, voyagerRelationshipsDashSentInvitationViews.6f571b3dcee46f55815d0f993e0382d8, voyagerRelationshipsDashSentInvitationViews.aa624bb66571483c48ae2033fa002789 |
| [<init>](#be08d669ff1ebe95) |  |  |
| [receivedInvitationViews](#1d8aacfdcd7c09cb) | arg0: java.lang.Integer, arg1: java.util.List, arg2: java.lang.String, arg3: java.lang.Integer | voyagerRelationshipsDashInvitationViews.48949225027e0a85d063176777f08e7f |
| [getDataManagerRequest](#3c2c723a59463229) |  | SCREENING_QUESTION_SETTINGS, voyagerHiringDashJobApplications.53b710c1e94f1bcd4c4032ac02ac8f76, voyagerJobsDashJobPostingDetailSections.8bb64347bcaddd4a9eb021a1fc73e991, voyagerJobsDashJobPostings.8fe83b29b1d44cbdffc04c99c2603526, voyagerJobsDashJobSeekerFormActionCard.34072c343249cbdf8a58484db90907d3, voyagerJobsDashSeekerNextBestAction.64dc61e096899dfa2444ee51ba61d1c9, voyagerJobsDashSeekerNextBestAction.e9db774ac9aa31e9b50228498a95503c |
| [getRequestForPage](#8775566053ef8437) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | PROFESSIONAL_EVENT_DASH_MANAGE_PARTICIPANTS |
| [onClick](#fc1bfe0ed4ab7dce) | arg0: android.view.View | RATE_THE_APP_FEEDBACK |
| [routesAndMiniProfile](#b0e8f36f5b4e4de4) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.growth.heathrow.HeathrowSource, arg3: java.lang.String | MINIPROFILE, SUGGESTED_ROUTES |
| [getDeeplinkIntent](#31914b6119c6e823) | arg0: android.content.Context, arg1: androidx.collection.ArrayMap, arg2: java.lang.String, arg3: com.linkedin.android.deeplink.routes.LinkingRoutes, arg4: com.google.android.gms.common.internal.zzv |  |
| [getDeeplinkIntent](#e7a6bc91a5f8deca) | arg0: android.content.Context, arg1: androidx.collection.ArrayMap, arg2: java.lang.String, arg3: com.linkedin.android.deeplink.routes.LinkingRoutes, arg4: com.google.android.gms.common.internal.zzv |  |
| [getDeeplinkIntent](#2ba33fbd917e1ff3) | arg0: android.content.Context, arg1: androidx.collection.ArrayMap, arg2: java.lang.String, arg3: com.linkedin.android.deeplink.routes.LinkingRoutes, arg4: com.google.android.gms.common.internal.zzv |  |
| [getDataRequestForRange](#3bdb152c8ab7da86) | arg0: int, arg1: int, arg2: com.linkedin.data.lite.DataTemplate |  |
| [buildConnectionsRoute](#49a87eb71593466e) | arg0: com.linkedin.android.pegasus.gen.common.Urn | RELATIONSHIPS_DASH_DISCOVERY |
| [getDataRequestForRange](#22decdd20787398a) | arg0: int, arg1: int, arg2: com.linkedin.data.lite.DataTemplate | RELATIONSHIPS_DASH_DISCOVERY, RELATIONSHIPS_DISCOVERY |
| [getRequestForPage](#868a7765e41a148b) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [getRequestForPage](#7a5ab5da449bf1b0) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [getRequestForPage](#63f1cdb3eb369cac) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | RELATIONSHIPS_DASH_DISCOVERY |
| [getCohortFinderSeeAllRoute](#7373347d0c1f712b) | arg0: int, arg1: int, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.util.List | RELATIONSHIPS_DASH_DISCOVERY |
| [<clinit>](#8bf3beaa6f0d9590) |  |  |
| [accept](#17b70be79ff32890) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.voyager.relationships.genericinvitations.GenericInvitationType, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.relationships.invitation.Invitation, arg6: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg7: boolean |  |
| [batchSendInvite](#4824e8c0d88cd521) | arg0: java.util.List, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.relationships.invitation.GenericInvitationType, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: boolean |  |
| [ignore](#6d0946545096a137) | arg0: java.lang.String, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.voyager.relationships.genericinvitations.GenericInvitationType, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.relationships.invitation.Invitation, arg6: boolean, arg7: boolean |  |
| [reject](#173fe54b24c0297d) | arg0: java.lang.String, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.voyager.relationships.genericinvitations.GenericInvitationType, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: boolean |  |
| [sendInvite](#5b2e1f7522692a86) | arg0: com.linkedin.android.pegasus.gen.voyager.growth.invitation.NormInvitation, arg1: com.linkedin.xmsg.Name, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: boolean, arg4: java.lang.String, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.relationships.invitation.CustomInvitePrefillTemplateType |  |
| [updateConnectAction](#6ee7b53a1a50399c) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.actions.connect.ConnectActionStateType |  |
| [buildInvitationActionRoute](#4be0e4ab9e2bd9d6) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String | GROWTH_DASH_INVITATIONS |
| [<init>](#3b22319aa2bdfb4c) | arg0: com.linkedin.android.mynetwork.invitations.InvitationActionsRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.util.Set, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [getDataManagerRequest](#7171ca4ef794c85e) |  |  |
| [<init>](#9a76984b93a55cc9) | arg0: boolean, arg1: com.linkedin.android.mynetwork.invitations.InvitationActionsRepository, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: java.lang.String |  |
| [getDataManagerRequest](#2502f1f4cb918256) |  |  |
| [<init>](#bdf7a9a844717106) | arg0: com.linkedin.android.mynetwork.invitations.InvitationActionsRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [getDataManagerRequest](#24ff62e1abaea4eb) |  |  |
| [<init>](#c8ed4442e1cda28d) | arg0: com.linkedin.android.mynetwork.invitations.InvitationActionsRepository, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [getDataManagerRequest](#3fe4b750a142089f) |  | MY_NETWORK_CONNECT_DASH |
| [<init>](#14b489691a84c2ba) | arg0: com.linkedin.android.mynetwork.invitations.InvitationActionsRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [getDataManagerRequest](#5161b861a6803886) |  |  |
| [writeMemberRelationshipToCache](#73013c26e3e69e3a) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.relationships.MemberRelationship |  |
| [getRequestForPage](#69799f0bfc0f673f) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerRelationshipsDashInvitations.dfda5c3d4c0b04063d8586008ead861f, voyagerRelationshipsDashSentInvitationViews.aa624bb66571483c48ae2033fa002789 |
| [<init>](#0a70d73d2a94c7e9) | arg0: com.linkedin.android.mynetwork.invitations.InvitationsDashRepositoryImpl, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String, arg4: int |  |
| [getDataManagerRequest](#038b42db6500b8a9) |  | voyagerRelationshipsDashGenericInvitationFacets.bcf7fd6ab6da9da38294e2bda5cdb4c7, voyagerRelationshipsDashGenericInvitationFacets.f5e2780d7467919388c8d47af6fa1ab6 |
| [fetchCustomInvitationComposeView](#c4763724fd8e8a89) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [attachViewData](#aea4fbc6f175dcb0) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [<init>](#3605aeb2218f47b4) | arg0: com.linkedin.android.mynetwork.invitations.InvitationsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#a2ec9d0bea988d39) |  | PROFILE_DASH, voyagerIdentityDashProfiles.df8797a5329e7b47a1b95dc6a11ed424 |
| [getNormInvitationFromCache](#08ab39510bca8e7a) | arg0: java.lang.String |  |
| [inflateContainer](#a160aceb095aa9aa) | arg0: android.view.View, arg1: android.view.LayoutInflater |  |
| [onLoadWithArgument](#57f861620e0e4c86) | arg0: java.lang.Object |  |
| [fetchInviteesStatus](#7d4f27c477c07821) | arg0: java.util.List |  |
| [sendInvitations](#6ae2a9c766067bba) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.util.ArrayList |  |
| [getRequestForPage](#ac9ddd14ba885973) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [getRequestForPage](#847c425d2f255eb0) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [<init>](#90cdade269d1d535) | arg0: com.linkedin.android.mynetwork.invitations.InviteePickerSearchRepository, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: boolean |  |
| [getAggregateRequestBuilder](#4940b92c50e85dfd) |  | MUX |
| [access$300](#d1b0529f6a5e688d) | arg0: com.linkedin.android.mynetwork.invitations.InviteePickerSearchRepository, arg1: java.lang.String |  |
| [buildCommunityInviteeSuggestionsRoute](#24aab21d557939c6) | arg0: java.lang.String | GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTIONS |
| [buildConnectionsRoute](#11b1b87bff909d2b) |  | MY_NETWORK_CONNECTIONS |
| [buildFuseLimitRoute](#a89630b4946ce88f) | arg0: java.lang.String | GROWTH_DASH_COMMUNITY_INVITER_STATISTICS |
| [fetchSuggestedInviteesByFilters](#b2855bb116b8e06f) | arg0: java.lang.String, arg1: com.linkedin.android.search.filters.SearchFiltersMapImpl, arg2: boolean, arg3: int, arg4: int, arg5: com.linkedin.android.infra.paging.PagedConfig, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [updateInviteesCount](#768bc97b5eb1a426) | arg0: int |  |
| [onChanged](#ecaa37c1879797a4) | arg0: java.lang.Object |  |
| [onCheckedChanged](#1450fb869c444018) | arg0: android.widget.CompoundButton, arg1: boolean |  |
| [attachViewData](#b90c7d491c9d277f) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [maybeShowToast](#c55011d6cd896767) | arg0: com.linkedin.android.mynetwork.invitations.InvitationActionResultUiData, arg1: com.linkedin.android.infra.app.BaseActivity |  |
| [invoke](#bea15c45f11ae270) | arg0: java.lang.Object |  |
| [invoke](#0bd0f2d844e45d12) | arg0: java.lang.Object |  |
| [makeGroupsFollowedRoute](#affde3d41dbe9d0d) | arg0: java.lang.String | GROUPS_DASH |
| [invoke](#1568979f8d6f1042) | arg0: java.lang.Object |  |
| [onChanged](#f75ba2bc2422d6eb) | arg0: java.lang.Object |  |
| [apply](#2f63fafb31d3c4f8) | arg0: java.lang.Object | RELATIONSHIPS_DISCOVERY |
| [onLoadWithArgument](#d00b51125e126576) | arg0: java.lang.Object | CONNECTIONS_SUMMARY, GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTIONS, JOB_ACTIVITY_CARDS |
| [onLoadWithArgument](#3c535d8fafb9051f) | arg0: java.lang.Object | voyagerIdentityDashEdgeSettings.ded7c622608df4826603acf5d0862113, voyagerNotificationsDashSettings.671196fac77372780dd4dc5646c57c8e, voyagerPremiumDashAnalyticsView.43462b9fcc5f7de8ca8d162b142918ca, voyagerPremiumDashAnalyticsView.5bc5f75cc0a06d43511900834cea30fe, voyagerPremiumDashAnalyticsView.7304d0abf37b70ad3b8d7949cdaf81dd |
| [onLoadWithArgument](#8dcf433a3d6005bb) | arg0: java.lang.Object |  |
| [onClick](#737441b9b2fdbef4) | arg0: android.view.View |  |
| [getDataRequestForRange](#4f7393df37f3dc86) | arg0: int, arg1: int, arg2: com.linkedin.data.lite.DataTemplate |  |
| [deletePymkFromLocalStoreOnly](#5d5e71f844049ab4) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [getPymkDeleteRequest](#ce56615e291d5606) | arg0: java.lang.String, arg1: int, arg2: com.linkedin.android.tracking.v2.event.PageInstance | RELATIONSHIPS_PEOPLE_YOU_MAY_KNOW |
| [pymkRoute](#348a960375957080) | arg0: int, arg1: int, arg2: java.lang.String | RELATIONSHIPS_PEOPLE_YOU_MAY_KNOW |
| [removeDiscoveryEntityCard](#1d14dc829a0912a3) | arg0: com.linkedin.android.pegasus.gen.voyager.relationships.shared.discovery.DiscoveryEntity, arg1: java.lang.String |  |
| [<init>](#938fe59ed8fff918) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: int |  |
| [<init>](#cd3f5bd3e4d11510) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#2da98650cdc7048c) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [<init>](#cc286c126cb69c6a) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#f6c4de76b17c8d4a) |  | GROUPS_DASH_MEMBERSHIPS, JOB_ALERT_CREATE_ELIGIBILITIES, NOTIFICATION_EDGE_SETTING, PROFILE_DASH_SKILLS, RELATIONSHIPS_DASH_DISCOVERY, RELATIONSHIPS_DISCOVERY |
| [onViewCreated](#8c15697e1b685fc2) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<clinit>](#3e1626d18d47e448) |  |  |
| [getDataBinder](#71205a26cc01bca1) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [internalGetViewDataBinding0$10](#db2fdc3ecfe9383c) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |

<a id="019894c69ca7a5cb"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/abi/AbiFragment$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/121747`, `https://www.linkedin.com/help/linkedin/answer/98195`, `https://www.linkedin.com/mynetwork/settings/manage-syncing/?trk=psettings_manage_contacts_prefs`.

<a id="5c31bd7a062d7864"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/mynetwork/abi/AbiFragment$$ExternalSyntheticLambda1;->invoke()Ljava/lang/Object;
```


<a id="9c68fdb3e75d77ed"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/mynetwork/abi/AbiUploadFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="4a0e5036255a4587"></a>

## onViewCreated

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/abi/GoogleContactsImportAuthFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.googleapis.com/auth/contacts.other.readonly`.

<a id="fb445c33ab896c7a"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/mynetwork/cohorts/CohortsFeature$$ExternalSyntheticLambda6;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/messaging/sponsored/SponsoredMessagingCreateConversationBundle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttributeData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/actor/ActorComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/button/ButtonComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/contextualheader/ContextualHeaderComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/entity/EntityComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LinkedInVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/navigation/FeedNavigationContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AdExperienceWithinMessagingInboxType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/ConversationCreateResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation$Builder;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message$Builder;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessageBodyRenderFormat;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/notifications/InvitationAcceptanceNotificationsSummaryCard;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/notifications/InvitationAcceptanceNotificationsSummaryCardAction;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/notifications/MyNetworkNotification$Notification;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/notifications/MyNetworkNotification;`. See the model inventory for field types.

<a id="5c32fd14780c1f1f"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/cohorts/CohortsFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="960fd5190063d98a"></a>

## attachViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/cohorts/CohortsSeriesCardPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/pulse/`.

<a id="e728e3f78c1c507d"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/cohorts/DashCohortsFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="567a15fbf8ad9319"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/connections/ConnectionsRepository$deleteConnection$rawResult$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/json/JSONObject;)V
```


<a id="7d195be6d216b2d9"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/connections/ConnectionsRepository$deleteConnection$rawResult$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `CONNECTIONS_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="ee205dede9c61cf9"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/curationHub/EntityListFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a702683`.

<a id="9518debcdfa8dd79"></a>

## attachViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/curationHub/RestrictedAccountFilteringBannerPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1421099`.

<a id="e1c8e6634509b682"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/discovery/EntityCardUtil$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/ContentSeries;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/news/story/`, `https://www.linkedin.com/pulse/`.

<a id="a90fcd3f22e96a5d"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/discovery/EntityCardUtil$8;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/ScreenContext;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="48fb1657bbbc6f59"></a>

## getCardClickListener

DEX: `classes5.dex`. Return: `com.linkedin.android.infra.accessibility.AccessibleOnClickListener`.

```text
Lcom/linkedin/android/mynetwork/discovery/EntityCardUtil;->getCardClickListener(Lcom/linkedin/android/mynetwork/discovery/DiscoveryCardViewData;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/navigation/NavigationController;Lcom/linkedin/android/mynetwork/shared/DiscoveryEntitiesFeature;Lcom/linkedin/android/architecture/feature/FeatureViewModel;)Lcom/linkedin/android/infra/accessibility/AccessibleOnClickListener;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntityType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/pulse/`.

<a id="3ca31e039cae4e36"></a>

## getCohortFinderSeeAllRoute

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/mynetwork/discoveryDrawer/DashDiscoveryDrawerRepositoryImpl;->getCohortFinderSeeAllRoute(IILjava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;
```

Central routes: `RELATIONSHIPS_DASH_DISCOVERY`.

<a id="7c5a6350242d090a"></a>

## getUseCaseFinderSeeAllRoute

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/mynetwork/discoveryDrawer/DashDiscoveryDrawerRepositoryImpl;->getUseCaseFinderSeeAllRoute(IILjava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;
```

Central routes: `RELATIONSHIPS_DASH_DISCOVERY`.

<a id="4436b81036e1e431"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/discoveryDrawer/DiscoveryDrawerRepository$$ExternalSyntheticLambda1;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="8b28350bdd2d41d8"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.GetRequestConfig`.

```text
Lcom/linkedin/android/mynetwork/discoveryDrawer/DiscoveryDrawerRepository$$ExternalSyntheticLambda1;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/GetRequestConfig;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="0ee9e660f8fe5138"></a>

## discoverySeeAllRoute

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/mynetwork/discoveryDrawer/DiscoveryDrawerRepository;->discoverySeeAllRoute(Ljava/lang/String;ILjava/lang/String;ILjava/lang/String;)Ljava/lang/String;
```

Central routes: `RELATIONSHIPS_DISCOVERY`.

<a id="4ecd2ebb86de6661"></a>

## peopleProfileFollowsSeeAllRoute

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/mynetwork/discoveryDrawer/DiscoveryDrawerRepository;->peopleProfileFollowsSeeAllRoute(Ljava/lang/String;IILjava/lang/String;)Ljava/lang/String;
```

Central routes: `RELATIONSHIPS_DISCOVERY`.

<a id="94d27f6617b43a84"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/graphql/MynetworkGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerContactsDashDeviceUploadedContacts.90efc8aabafc3e02c274f9457c58e2d0`, `voyagerIdentityDashProfiles.df8797a5329e7b47a1b95dc6a11ed424`, `voyagerRelationshipsDashCustomInviteComposeView.f24aabf015c1d32204ca25f61b355877`, `voyagerRelationshipsDashDiscoverySections.82bea624396a0aedda9d818ff7554a2a`, `voyagerRelationshipsDashGenericInvitationFacets.bcf7fd6ab6da9da38294e2bda5cdb4c7`, `voyagerRelationshipsDashGenericInvitationFacets.f5e2780d7467919388c8d47af6fa1ab6`, `voyagerRelationshipsDashInvitationViews.48949225027e0a85d063176777f08e7f`, `voyagerRelationshipsDashInvitations.dfda5c3d4c0b04063d8586008ead861f`, `voyagerRelationshipsDashInvitationsSummary.c6a67bca4266e90bcf7312a887c031cd`, `voyagerRelationshipsDashSentInvitationViews.6f571b3dcee46f55815d0f993e0382d8`, `voyagerRelationshipsDashSentInvitationViews.aa624bb66571483c48ae2033fa002789`.

<a id="be08d669ff1ebe95"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/graphql/MynetworkGraphQLClient;-><init>()V
```


<a id="1d8aacfdcd7c09cb"></a>

## receivedInvitationViews

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/mynetwork/graphql/MynetworkGraphQLClient;->receivedInvitationViews(Ljava/lang/Integer;Ljava/util/List;Ljava/lang/String;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `count` | `parameter:arg0` | Unknown |
| `includeInsights` | `field:Ljava/lang/Boolean;->TRUE Ljava/lang/Boolean;` | Unknown |
| `invitationTypes` | `register:v5` | Unknown |
| `paginationToken` | `register:v6` | Unknown |
| `start` | `register:v7` | Unknown |

Persisted queries: `voyagerRelationshipsDashInvitationViews.48949225027e0a85d063176777f08e7f`.
Response fields: `relationshipsDashInvitationViewsByReceived`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationView;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="3c2c723a59463229"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/heathrow/HeathrowCardToastFactory$$ExternalSyntheticLambda0;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `jobApplicationUrns` | `singletonList(field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingNextBestAction;->BUILDER Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingNextBestActionBuilder;)` | Unknown |
| `jobPostingUrn` | `generateRequestBuilder(field:Lcom/linkedin/android/hiring/applicants/JobApplicationRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/hiring/applicants/JobApplicationRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,voyagerHiringDashJobApplications.53b710c1e94f1bcd4c4032ac02ac8f76,H` | Unknown |
| `submissionContext` | `register:v9` | Unknown |
| `doSubmitIntentJobsDashSeekerNextBestAction` | `toFormElementInputForInputList(register:v9)` | Unknown |
| `doSubmitFormJobsDashSeekerNextBestAction` | `toFormElementInputForInputList(register:v10)` | Unknown |
| `formType` | `register:v8` | Unknown |
| `jobPostingId` | `valueOf(parseLong(generateRequestBuilder(field:Lcom/linkedin/android/careers/nba/NextBestActionsRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,m(field:Lcom/linkedin/android/careers/nba/NextBestActionsRepository;->careersGraphQLClient Lcom/linkedin/android/caree,singleton(field:Lcom/linkedin/android/careers/jobdetail/JobDetailPemMetadata;->JOB_SEEKER_S` | Unknown |
| `trackingId` | `register:v9` | Unknown |

Central routes: `SCREENING_QUESTION_SETTINGS`.
Persisted queries: `voyagerHiringDashJobApplications.53b710c1e94f1bcd4c4032ac02ac8f76`, `voyagerJobsDashJobPostingDetailSections.8bb64347bcaddd4a9eb021a1fc73e991`, `voyagerJobsDashJobPostings.8fe83b29b1d44cbdffc04c99c2603526`, `voyagerJobsDashJobSeekerFormActionCard.34072c343249cbdf8a58484db90907d3`, `voyagerJobsDashSeekerNextBestAction.64dc61e096899dfa2444ee51ba61d1c9`, `voyagerJobsDashSeekerNextBestAction.e9db774ac9aa31e9b50228498a95503c`.
Response fields: `doSubmitFormJobsDashSeekerNextBestAction`, `doSubmitIntentJobsDashSeekerNextBestAction`, `doSubmitJobsDashJobSeekerFormActionCard`, `jobsDashJobPostingDetailSectionsByJobPostingId`, `jobsDashJobPostingsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionCompletion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplication;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingNextBestAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingDetailSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobSeekerSuccessCard;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="8775566053ef8437"></a>

## getRequestForPage

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/heathrow/HeathrowCardToastFactory$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PROFESSIONAL_EVENT_DASH_MANAGE_PARTICIPANTS`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventManageParticipant;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="fc1bfe0ed4ab7dce"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/heathrow/HeathrowCardToastFactory$1;->onClick(Landroid/view/View;)V
```

Central routes: `RATE_THE_APP_FEEDBACK`.
Model declarations: `Lcom/linkedin/android/messaging/tenor/MessagingTenorSearchResultViewData;`, `Lcom/linkedin/android/mynetwork/invitations/InviteeSuggestionViewData;`, `Lcom/linkedin/android/notifications/pill/NotificationPillBottomSheetItemViewData;`, `Lcom/linkedin/android/notifications/pill/NotificationPillBottomSheetViewData;`, `Lcom/linkedin/android/notifications/pill/NotificationsPillViewData;`, `Lcom/linkedin/android/pages/admin/PagesAdminMessagingCountViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/StorylineInsightViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPill$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInvitationType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/common/TimeRange;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/RTAFeedback$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/deco/organization/productsmarketplace/OrganizationProductReview;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/notifications/InvitationAcceptanceNotificationsSummaryCardAction;`, `Lcom/linkedin/android/pegasus/gen/voyager/search/SearchQuery$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/search/SearchQueryParam$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/search/SearchType;`, `Lcom/linkedin/android/premium/value/invitations/FollowersOfSimilarPagesFiltersButtonViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/learning-app`, `https://play.google.com/store/paymentmethods`.

<a id="b0e8f36f5b4e4de4"></a>

## routesAndMiniProfile

DEX: `classes5.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/mynetwork/heathrow/InvitationActionRepository;->routesAndMiniProfile(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/growth/heathrow/HeathrowSource;Ljava/lang/String;)Landroidx/lifecycle/MediatorLiveData;
```

Central routes: `MINIPROFILE`, `SUGGESTED_ROUTES`.

<a id="31914b6119c6e823"></a>

## getDeeplinkIntent

DEX: `classes5.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/mynetwork/heathrow/InviteAcceptIntent;->getDeeplinkIntent(Landroid/content/Context;Landroidx/collection/ArrayMap;Ljava/lang/String;Lcom/linkedin/android/deeplink/routes/LinkingRoutes;Lcom/google/android/gms/common/internal/zzv;)Landroid/content/Intent;
```


<a id="e7a6bc91a5f8deca"></a>

## getDeeplinkIntent

DEX: `classes5.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/mynetwork/heathrow/InviteIgnoreIntent;->getDeeplinkIntent(Landroid/content/Context;Landroidx/collection/ArrayMap;Ljava/lang/String;Lcom/linkedin/android/deeplink/routes/LinkingRoutes;Lcom/google/android/gms/common/internal/zzv;)Landroid/content/Intent;
```


<a id="2ba33fbd917e1ff3"></a>

## getDeeplinkIntent

DEX: `classes5.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/mynetwork/heathrow/SendInviteIntent;->getDeeplinkIntent(Landroid/content/Context;Landroidx/collection/ArrayMap;Ljava/lang/String;Lcom/linkedin/android/deeplink/routes/LinkingRoutes;Lcom/google/android/gms/common/internal/zzv;)Landroid/content/Intent;
```


<a id="3bdb152c8ab7da86"></a>

## getDataRequestForRange

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/home/DashMyNetworkHomeRepository$2;->getDataRequestForRange(IILcom/linkedin/data/lite/DataTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/mynetwork/home/DashMyNetworkHomeRepository$2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="49a87eb71593466e"></a>

## buildConnectionsRoute

DEX: `classes5.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/mynetwork/home/DashMyNetworkHomeRepository;->buildConnectionsRoute(Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroid/net/Uri;
```

Central routes: `RELATIONSHIPS_DASH_DISCOVERY`.

<a id="22decdd20787398a"></a>

## getDataRequestForRange

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/home/MyNetworkHomeRepository$1;->getDataRequestForRange(IILcom/linkedin/data/lite/DataTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `RELATIONSHIPS_DASH_DISCOVERY`, `RELATIONSHIPS_DISCOVERY`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="868a7765e41a148b"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.GetRequestConfig`.

```text
Lcom/linkedin/android/mynetwork/home/MyNetworkRepository$$ExternalSyntheticLambda2;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/GetRequestConfig;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="7a5ab5da449bf1b0"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/home/MyNetworkRepository$$ExternalSyntheticLambda5;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="63f1cdb3eb369cac"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.GetRequestConfig`.

```text
Lcom/linkedin/android/mynetwork/home/MyNetworkRepository$$ExternalSyntheticLambda5;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/GetRequestConfig;
```

Central routes: `RELATIONSHIPS_DASH_DISCOVERY`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryEntityViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="7373347d0c1f712b"></a>

## getCohortFinderSeeAllRoute

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/mynetwork/home/MyNetworkRoutes;->getCohortFinderSeeAllRoute(IILjava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/util/List;)Ljava/lang/String;
```

Central routes: `RELATIONSHIPS_DASH_DISCOVERY`.

<a id="8bf3beaa6f0d9590"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionManager$ActionType;-><clinit>()V
```


<a id="17b70be79ff32890"></a>

## accept

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionManagerImpl;->accept(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Z)Landroidx/lifecycle/LiveData;
```


<a id="4824e8c0d88cd521"></a>

## batchSendInvite

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionManagerImpl;->batchSendInvite(Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInvitationType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Z)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/mynetwork/shared/NormInvitationDataProvider;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInvitationType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInviterUnionForWrite$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation$Builder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/common/PhoneNumber;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/abi/GuestContact$Handle;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/abi/GuestContact;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation;`. See the model inventory for field types.

<a id="6d0946545096a137"></a>

## ignore

DEX: `classes5.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionManagerImpl;->ignore(Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;ZZ)Landroidx/lifecycle/MediatorLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;`. See the model inventory for field types.

<a id="173fe54b24c0297d"></a>

## reject

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionManagerImpl;->reject(Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Z)Landroidx/lifecycle/LiveData;
```


<a id="5b2e1f7522692a86"></a>

## sendInvite

DEX: `classes5.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionManagerImpl;->sendInvite(Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation;Lcom/linkedin/xmsg/Name;Lcom/linkedin/android/tracking/v2/event/PageInstance;ZLjava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CustomInvitePrefillTemplateType;)Landroidx/lifecycle/MutableLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/connect/ConnectActionStateType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitee$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InviteeUnion$Builder;`, `Lcom/linkedin/android/pegasus/gen/common/PhoneNumber;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/GenericInvitee;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/InviteeEmail;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/InviteePhone;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/InviteeProfile;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/InviteeVanityName;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation$Invitee;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation;`. See the model inventory for field types.

<a id="6ee7b53a1a50399c"></a>

## updateConnectAction

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionManagerImpl;->updateConnectAction(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/connect/ConnectActionStateType;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/connect/ConnectAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/connect/ConnectActionStateType;`. See the model inventory for field types.

<a id="4be0e4ab9e2bd9d6"></a>

## buildInvitationActionRoute

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$Companion;->buildInvitationActionRoute(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;)Ljava/lang/String;
```

Central routes: `GROWTH_DASH_INVITATIONS`.

<a id="3b22319aa2bdfb4c"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$accept$1;-><init>(Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="7171ca4ef794c85e"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$accept$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$accept$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="9a76984b93a55cc9"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$ignore$1;-><init>(ZLcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="2502f1f4cb918256"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$ignore$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$ignore$1;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="bdf7a9a844717106"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$reject$1;-><init>(Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="24ff62e1abaea4eb"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$reject$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$reject$1;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="c8ed4442e1cda28d"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$verifyQuotaAndSendInvite$2;-><init>(Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3fe4b750a142089f"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$verifyQuotaAndSendInvite$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `MY_NETWORK_CONNECT_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationCreationResult;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="14b489691a84c2ba"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$withdraw$1;-><init>(Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="5161b861a6803886"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$withdraw$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository$withdraw$1;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/BatchActionResult;`. See the model inventory for field types.

<a id="73013c26e3e69e3a"></a>

## writeMemberRelationshipToCache

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository;->writeMemberRelationshipToCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;`. See the model inventory for field types.

<a id="69799f0bfc0f673f"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationsDashRepositoryImpl$$ExternalSyntheticLambda7;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationUrn` | `register:v4` | Unknown |
| `inviter` | `register:v4` | Unknown |
| `type` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInvitationType;->EVENT Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInvitationType;` | Unknown |

Persisted queries: `voyagerRelationshipsDashInvitations.dfda5c3d4c0b04063d8586008ead861f`, `voyagerRelationshipsDashSentInvitationViews.aa624bb66571483c48ae2033fa002789`.
Response fields: `relationshipsDashInvitationsByInviter`, `relationshipsDashSentInvitationViewsByAutoInvitesByOrganization`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInvitationType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/SentInvitationView;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="0a70d73d2a94c7e9"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationsDashRepositoryImpl$fetchSentInvitationFilters$graphQLLiveData$1;-><init>(Lcom/linkedin/android/mynetwork/invitations/InvitationsDashRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="038b42db6500b8a9"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationsDashRepositoryImpl$fetchSentInvitationFilters$graphQLLiveData$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerRelationshipsDashGenericInvitationFacets.bcf7fd6ab6da9da38294e2bda5cdb4c7`, `voyagerRelationshipsDashGenericInvitationFacets.f5e2780d7467919388c8d47af6fa1ab6`.
Response fields: `relationshipsDashGenericInvitationFacetsByPending`, `relationshipsDashGenericInvitationFacetsBySent`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/genericinvitation/GenericInvitationFacet;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c4763724fd8e8a89"></a>

## fetchCustomInvitationComposeView

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationsDashRepositoryImpl;->fetchCustomInvitationComposeView(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="aea4fbc6f175dcb0"></a>

## attachViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationsInviteeSuggestionsModuleEmptyInviteCreditsStatePresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a595204`.

<a id="3605aeb2218f47b4"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationsRepository$4;-><init>(Lcom/linkedin/android/mynetwork/invitations/InvitationsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="a2ec9d0bea988d39"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationsRepository$4;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `com.linkedin.voyager.dash.deco.identity.profile.LocalizedProfileWithEntities-105` | Unknown |

Central routes: `PROFILE_DASH`.
Persisted queries: `voyagerIdentityDashProfiles.df8797a5329e7b47a1b95dc6a11ed424`.
Response fields: `identityDashProfilesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`. See the model inventory for field types.

<a id="08ab39510bca8e7a"></a>

## getNormInvitationFromCache

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InvitationsRepository;->getNormInvitationFromCache(Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="a160aceb095aa9aa"></a>

## inflateContainer

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteHeaderTooltipBottomSheetFragment;->inflateContainer(Landroid/view/View;Landroid/view/LayoutInflater;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6202478`.

<a id="57f861620e0e4c86"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature$2;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;`. See the model inventory for field types.

<a id="7d4f27c477c07821"></a>

## fetchInviteesStatus

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;->fetchInviteesStatus(Ljava/util/List;)V
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteePickerCardViewData;`, `Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;`. See the model inventory for field types.

<a id="6ae2a9c766067bba"></a>

## sendInvitations

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;->sendInvitations(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/ArrayList;)V
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipStatus;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="ac9ddd14ba885973"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository$$ExternalSyntheticLambda0;`. See the model inventory for field types.

<a id="847c425d2f255eb0"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository$$ExternalSyntheticLambda1;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviteeSuggestion;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="90cdade269d1d535"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository$3;-><init>(Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Z)V
```


<a id="4940b92c50e85dfd"></a>

## getAggregateRequestBuilder

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository$3;->getAggregateRequestBuilder()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```

Central routes: `MUX`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviteeSuggestion;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="d1b0529f6a5e688d"></a>

## access$300

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository;->access$300(Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository;Ljava/lang/String;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviterStatistics;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="24aab21d557939c6"></a>

## buildCommunityInviteeSuggestionsRoute

DEX: `classes5.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository;->buildCommunityInviteeSuggestionsRoute(Ljava/lang/String;)Landroid/net/Uri;
```

Central routes: `GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTIONS`.

<a id="11b1b87bff909d2b"></a>

## buildConnectionsRoute

DEX: `classes5.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository;->buildConnectionsRoute()Landroid/net/Uri;
```

Central routes: `MY_NETWORK_CONNECTIONS`.

<a id="a89630b4946ce88f"></a>

## buildFuseLimitRoute

DEX: `classes5.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository;->buildFuseLimitRoute(Ljava/lang/String;)Landroid/net/Uri;
```

Central routes: `GROWTH_DASH_COMMUNITY_INVITER_STATISTICS`.

<a id="b2855bb116b8e06f"></a>

## fetchSuggestedInviteesByFilters

DEX: `classes5.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteePickerSearchRepository;->fetchSuggestedInviteesByFilters(Ljava/lang/String;Lcom/linkedin/android/search/filters/SearchFiltersMapImpl;ZIILcom/linkedin/android/infra/paging/PagedConfig;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/MutableLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchQueryForInput$Builder;`. See the model inventory for field types.

<a id="768bc97b5eb1a426"></a>

## updateInviteesCount

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteeReviewFragment;->updateInviteesCount(I)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/104319/invite-connections-to-follow-your-linkedin-page`, `https://www.linkedin.com/help/linkedin/answer/a590020`.

<a id="ecaa37c1879797a4"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteeSearchFragment$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a590020`.

<a id="1450fb869c444018"></a>

## onCheckedChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/InviteeSearchPresenter$2;->onCheckedChanged(Landroid/widget/CompoundButton;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PremiumPageSettings$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PremiumPageSettings;`. See the model inventory for field types.

<a id="b90c7d491c9d277f"></a>

## attachViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/PendingInvitationPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationView;`. See the model inventory for field types.

<a id="c55011d6cd896767"></a>

## maybeShowToast

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/invitations/RelationshipsToastManager;->maybeShowToast(Lcom/linkedin/android/mynetwork/invitations/InvitationActionResultUiData;Lcom/linkedin/android/infra/app/BaseActivity;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/67401/verifying-your-email-address-on-linkedin`, `https://www.linkedin.com/help/linkedin/answer/69689/network-size-limit`, `https://www.linkedin.com/help/linkedin/answer/a702683`.

<a id="bea15c45f11ae270"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/mynetwork/invitations/premiumpages/InviteeAutoInviteFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PremiumPageSettings;`. See the model inventory for field types.

<a id="0bd0f2d844e45d12"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/mynetwork/invitations/premiumpages/InviteeAutoInviteSectionPresenter$$ExternalSyntheticLambda6;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6232587`.

<a id="affde3d41dbe9d0d"></a>

## makeGroupsFollowedRoute

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/mynetwork/mycommunities/MyCommunitiesRepository;->makeGroupsFollowedRoute(Ljava/lang/String;)Ljava/lang/String;
```

Central routes: `GROUPS_DASH`.

<a id="1568979f8d6f1042"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/notifications/NotificationsMultiSettingFeature$EdgeSettingUpdateArgument;`, `Lcom/linkedin/android/pages/admin/PagesAdminRequesterViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSettingOptionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/EdgeSettingEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NurtureCardSettingEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationRole$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Role;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/RoleState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryCohortViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntityCohort;`. See the model inventory for field types.

<a id="f75ba2bc2422d6eb"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkFeature$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteePickerCardViewData;`, `Lcom/linkedin/android/mynetwork/invitations/InviteeSuggestionViewData;`, `Lcom/linkedin/android/mynetwork/invitations/InviteeSuggestionsAndConnectionsSummaryResponse;`, `Lcom/linkedin/android/notifications/NotificationsAggregateViewData;`, `Lcom/linkedin/android/pages/admin/edit/PagesAdminEditFeature;`, `Lcom/linkedin/android/pages/organization/CompanyAdminEditAggregateResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/NotificationsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationFilter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationPermissions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CommunityInviteeSuggestion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationCreationResult;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/abi/GuestContact;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/connection/ConnectionsSummary;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="2f63fafb31d3c4f8"></a>

## apply

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkFeature$$ExternalSyntheticLambda8;->apply(Ljava/lang/Object;)Ljava/lang/Object;
```

Central routes: `RELATIONSHIPS_DISCOVERY`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/article/ArticleComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialCoverageType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/navigation/FeedNavigationContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobsFeedMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProviderType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/FollowState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollow;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntityType;`, `Lcom/linkedin/android/promo/PromotionTemplateViewData;`. See the model inventory for field types.

<a id="d00b51125e126576"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Central routes: `CONNECTIONS_SUMMARY`, `GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTIONS`, `JOB_ACTIVITY_CARDS`.
Model declarations: `Lcom/linkedin/android/mynetwork/cc/DashConnectionsConnectionsRequest;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/MatchedTargetingFacet;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobActivityCard$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobActivityCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/pages/components/GAIFeedback;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/CohortReason$Builder;`, `Lcom/linkedin/android/typeahead/TypeaheadArguments;`. See the model inventory for field types.

<a id="3c535d8fafb9051f"></a>

## onLoadWithArgument

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkLiveData;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `identityDashEdgeSettingsIds` | `singletonList(toString(register:v33))` | Unknown |
| `useCase` | `register:v33` | Unknown |

Persisted queries: `voyagerIdentityDashEdgeSettings.ded7c622608df4826603acf5d0862113`, `voyagerNotificationsDashSettings.671196fac77372780dd4dc5646c57c8e`, `voyagerPremiumDashAnalyticsView.43462b9fcc5f7de8ca8d162b142918ca`, `voyagerPremiumDashAnalyticsView.5bc5f75cc0a06d43511900834cea30fe`, `voyagerPremiumDashAnalyticsView.7304d0abf37b70ad3b8d7949cdaf81dd`.
Response fields: `notificationsDashSettingsByUseCase`.
Model declarations: `Lcom/linkedin/android/media/pages/document/viewer/DocumentViewerArgumentData;`, `Lcom/linkedin/android/pages/member/PagesPeopleProfileRequest;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/View;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationSetting;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/premium/analytics/RequestContext;`, `Lcom/linkedin/android/premium/uam/chooser/PremiumChooserFlowRequest;`, `Lcom/linkedin/android/premium/uam/chooser/PremiumSurveyRequest;`, `Lcom/linkedin/android/premium/upsell/PremiumDashUpsellByPageRequest;`. See the model inventory for field types.

<a id="8dcf433a3d6005bb"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkPagedLiveData;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="737441b9b2fdbef4"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkPresenter$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/growth/abi/GuestContact$Handle;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/abi/GuestContact;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/InviteeEmail$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/InviteeProfile$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation$Invitee$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/pymk/PeopleYouMayKnow$Entity;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/pymk/PeopleYouMayKnow;`. See the model inventory for field types.

<a id="4f7393df37f3dc86"></a>

## getDataRequestForRange

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkRepository$2;->getDataRequestForRange(IILcom/linkedin/data/lite/DataTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/pymk/AggregatedPymkCollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/pymk/PeopleYouMayKnow;`. See the model inventory for field types.

<a id="5d5e71f844049ab4"></a>

## deletePymkFromLocalStoreOnly

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkRepository;->deletePymkFromLocalStoreOnly(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="ce56615e291d5606"></a>

## getPymkDeleteRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkRepository;->getPymkDeleteRequest(Ljava/lang/String;ILcom/linkedin/android/tracking/v2/event/PageInstance;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `RELATIONSHIPS_PEOPLE_YOU_MAY_KNOW`.

<a id="348a960375957080"></a>

## pymkRoute

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/mynetwork/pymk/PymkRepository;->pymkRoute(IILjava/lang/String;)Ljava/lang/String;
```

Central routes: `RELATIONSHIPS_PEOPLE_YOU_MAY_KNOW`.

<a id="1d14dc829a0912a3"></a>

## removeDiscoveryEntityCard

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/shared/DiscoveryEntitiesFeature;->removeDiscoveryEntityCard(Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="938fe59ed8fff918"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/shared/DiscoveryEntityRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="cd3f5bd3e4d11510"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/shared/DiscoveryEntityRepository$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="2da98650cdc7048c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/shared/DiscoveryEntityRepository$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="cc286c126cb69c6a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/shared/DiscoveryEntityRepository$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="f6c4de76b17c8d4a"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/mynetwork/shared/DiscoveryEntityRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `GROUPS_DASH_MEMBERSHIPS`, `JOB_ALERT_CREATE_ELIGIBILITIES`, `NOTIFICATION_EDGE_SETTING`, `PROFILE_DASH_SKILLS`, `RELATIONSHIPS_DASH_DISCOVERY`, `RELATIONSHIPS_DISCOVERY`.
Model declarations: `Lcom/linkedin/android/mynetwork/shared/DiscoveryEntityRepository$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/deco/jobs/search/FullJobAlertCreateEligibility;`. See the model inventory for field types.

<a id="8c15697e1b685fc2"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/shared/FuseEducationDialogFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/121808`.

<a id="3e1626d18d47e448"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/mynetwork/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="71205a26cc01bca1"></a>

## getDataBinder

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/mynetwork/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="db2fdc3ecfe9383c"></a>

## internalGetViewDataBinding0$10

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/mynetwork/view/DataBinderMapperImpl;->internalGetViewDataBinding0$10(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```
