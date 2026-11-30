# marketplaces: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [getErrorCode](#3c38a296ee8217c2) | arg0: java.lang.Throwable |  |
| [shouldTrackOopsError](#be0dc91f41b011f9) | arg0: com.linkedin.android.infra.network.InternetConnectionMonitor, arg1: java.lang.Throwable |  |
| [buildMarketplaceProjectStatusUpdateRoute](#edd4d1734f3fe56e) | arg0: boolean | MARKETPLACES_PROJECT_DETAILS |
| [buildSaveReviewAndNextActionRoute](#9fc1c0b2a181026e) |  | MARKETPLACES_DASH_REVIEW_INVITATION_FORM |
| [onClick](#253c91c505604f13) | arg0: android.content.DialogInterface, arg1: int | MARKETPLACES_SERVICES_PAGES_FORM |
| [<clinit>](#f807be33488de0ad) |  | MARKETPLACES_DASH_GENERIC_REQUESTS_FOR_PROPOSALS |
| [getShareMediaLiveData](#f73bbdf8ec577b79) | arg0: org.json.JSONObject, arg1: boolean |  |
| [<clinit>](#2526ef5b8d5b8e57) |  | voyagerContentcreationDashExternalUrlPreview.cc3614aef0a91da3a3d369fad170cd8f, voyagerIdentityDashOpenToCards.b8559d680dac2d9072eb39020d28c983, voyagerIdentityDashOpenToCards.c014867ff8299583ab51d7af48099d03, voyagerIdentityDashProfiles.393d7e5304c99edba21c8247d348fb9b, voyagerMarketplacesDashCareerExpertsRateAndReviewQuestions.0eed184db843dd1f50ea6b3328b7d669, voyagerMarketplacesDashMarketplaceProjectProposals.91987b03f58064a06b9cd61f8e7c75af, voyagerMarketplacesDashMarketplaceProjectProposals.f277a0764ca2d36ce05a2101b18148c5, voyagerMarketplacesDashMarketplaceProjectQuestionnaireQuestions.d3d8c7445897491b06a4f79901b3c668, voyagerMarketplacesDashMarketplaceProjects.7666573fe888fa835617185caabbdd5c, voyagerMarketplacesDashMarketplaceProjects.fb6e610ec36f5c0ff308e14c4d04d24e, voyagerMarketplacesDashMarketplaceReviews.af970844bd38b8e282a5db7a683d9b91, voyagerMarketplacesDashMarketplaceReviews.da7e066b1bf1e56af03a375787bc45be, voyagerMarketplacesDashMarketplacesNavigation.f2e664e390ac1192c2914a6a3366a527, voyagerMarketplacesDashMiniServicesPageForm.337fadead7a0e8884111962771cbe0f0, voyagerMarketplacesDashMiniServicesPageForm.a4d8af4b934fe23fec4cbb88a362880f, voyagerMarketplacesDashProductReviewForm.a50bb8c807f55aa3282c3a3a2aaea18c, voyagerMarketplacesDashProjectMessageCards.fe7b454abf3c83bb41e591cf78735b1c, voyagerMarketplacesDashProjectMessageSection.e105d576d96656426d674892d7a04a96, voyagerMarketplacesDashProposalSubmissionForm.738d8a960735c034c49c0283495b4bc1, voyagerMarketplacesDashProposalSubmissionForm.7cf8f01f5a7bcedb339fc15dd38363df, voyagerMarketplacesDashReviewInvitationBanner.f6dea9be28b8084562c3d635659e84d9, voyagerMarketplacesDashReviewInvitationCards.6ed05dd23a17022a444a2c4b314bd70f, voyagerMarketplacesDashReviewInvitationForm.027ce487ba011cc2b47b72ca3954d4b2, voyagerMarketplacesDashReviewInvitationForm.052e27ebb32f7b300d3a7a8a5e01075d, voyagerMarketplacesDashReviewInvitationForm.73b1833d8a41b00a5a363fe42ac3bd55, voyagerMarketplacesDashServiceMarketplaceEngagement.8546859034a35bf70bd2d36aeb28ba18, voyagerMarketplacesDashServiceMarketplaceQuestionnaires.22134f5e1c589ce4f52bb4c67519218b, voyagerMarketplacesDashServiceMarketplaceRequestDetails.e8b226d15033ea35eaef3651744fbe4f, voyagerMarketplacesDashServiceMarketplaceSkills.00da9bbce0718d49e368cd9c54c4d9f8, voyagerMarketplacesDashServiceMarketplaceSkills.ed2eb80d47c52ca68174fc3aa3134c26, voyagerMarketplacesDashServiceMarketplaceSkills.fcdd38d55ba75d93b63004f861f767aa, voyagerMarketplacesDashServicesPageForm.2abf2d4f9653b9de69beddae42e4d5a5, voyagerMarketplacesDashServicesPageForm.ce44e8d9ca526cd6b06bf63c8aac0282, voyagerMarketplacesDashServicesPageForm.d67e89bf3503546694eec906b4a8101a, voyagerMarketplacesDashServicesPageView.65d25c530909db2411dbbf958202fed8, voyagerMarketplacesDashServicesPageView.8aedb66ca5d169052ad0d5bba2b9cfae, voyagerMarketplacesDashServicesPageView.91760b3f8c8a3469c2ea631e0f21a0de, voyagerMarketplacesDashServicesPageView.d7fb55e8ccbbacb9a0bbe8bc65b583fc, voyagerMarketplacesDashSimilarServiceProvidersView.bc291fb61633b32fcd5b314a3d54a028, voyagerOrganizationDashMediaSections.83397e759f96f65daaef1010a373cb9d |
| [<init>](#d222be2511f9c6f0) |  |  |
| [marketplaceReviewsByReviewee](#8b23a7f8fe6200a3) | arg0: java.lang.Integer, arg1: java.lang.Integer, arg2: java.lang.String, arg3: java.lang.String | voyagerMarketplacesDashMarketplaceReviews.af970844bd38b8e282a5db7a683d9b91 |
| [serviceMarketplaceSkillByGroupingType](#8dd262fcd04d5528) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.marketplaces.ServiceSkillsGroupingType | voyagerMarketplacesDashServiceMarketplaceSkills.00da9bbce0718d49e368cd9c54c4d9f8 |
| [servicesPageViewByCompany](#71743cca2ba6f32f) | arg0: java.lang.String | voyagerMarketplacesDashServicesPageView.5f13d73d12206fe1460364e8b1407066 |
| [<init>](#91df5d02ada73509) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.marketplaces.opentovolunteer.OpenToVolunteerConfirmationRepository |  |
| [invokeSuspend](#f2eb658b43ce9af1) | arg0: java.lang.Object |  |
| [invoke](#0b47c23c8f90f70a) | arg0: java.lang.Object |  |
| [attachGraphQLPemTracking](#bf0718405e6b7fe2) | arg0: com.linkedin.android.pem.PemTracker, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [attachPemTracking](#ad54e982c1f008c0) | arg0: com.linkedin.android.pem.PemTracker, arg1: com.linkedin.android.datamanager.DataRequest$Builder, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchGraphQLService](#c6e65ffd373c9f03) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchSubService](#51bce9b1b8107418) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String | voyagerMarketplacesDashServiceMarketplaceSkills.fcdd38d55ba75d93b63004f861f767aa |
| [handleSelectedTypeAheadItemCacheKey](#404f4996e30687c1) | arg0: java.lang.String, arg1: boolean |  |
| [<init>](#aa30378df45962f2) | arg0: com.linkedin.android.marketplaces.servicemarketplace.marketplaceproject.MarketplaceProjectDetailsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.lang.String |  |
| [<init>](#f9f856fb24e6dc82) | arg0: com.linkedin.android.marketplaces.servicemarketplace.marketplaceproject.MarketplaceProjectDetailsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#23c7a4382a1a8edd) |  | voyagerMarketplacesDashMarketplaceProjectQuestionnaireQuestions.d3d8c7445897491b06a4f79901b3c668, voyagerMarketplacesDashMarketplaceProjects.fb6e610ec36f5c0ff308e14c4d04d24e |
| [updateMarketplaceProposalStatus](#18c652b76ec49c48) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.marketplaces.proposals.MarketplaceProjectProposalStatus |  |
| [onChanged](#dd86cceac23cc467) | arg0: java.lang.Object |  |
| [updateProposalStatus](#dcbc22b588206690) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.marketplaces.proposals.MarketplaceProjectProposalStatus, arg1: java.lang.String |  |
| [onChanged](#f4a592cf4ad5cdb9) | arg0: java.lang.Object |  |
| [withdrawInvitation](#658f2fbe393c6c43) | arg0: java.lang.String | MARKETPLACES_REVIEW_INVITATION_CARDS |
| [<init>](#72b69718c719cccb) | arg0: com.linkedin.android.marketplaces.servicemarketplace.ratingandreview.ClientListRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#7e43252f2db81b1d) |  | voyagerMarketplacesDashReviewInvitationBanner.f6dea9be28b8084562c3d635659e84d9, voyagerMarketplacesDashReviewInvitationCards.6ed05dd23a17022a444a2c4b314bd70f |
| [onClick](#7ef4c09e6ad28f57) | arg0: android.view.View |  |
| [<init>](#77381a104b52214b) | arg0: com.linkedin.android.marketplaces.servicemarketplace.ratingandreview.ReviewInviteeConfirmationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#bfb4ebed79e4d482) |  | voyagerMarketplacesDashReviewInvitationForm.052e27ebb32f7b300d3a7a8a5e01075d, voyagerMarketplacesDashReviewInvitationForm.73b1833d8a41b00a5a363fe42ac3bd55 |
| [<init>](#83204a6a77f06d32) | arg0: com.linkedin.android.marketplaces.servicemarketplace.ratingandreview.ReviewInviteeConfirmationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.JsonModel, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: int |  |
| [getDataManagerRequest](#39e2fc5c0e87d51d) |  |  |
| [onClick](#f41cf8b50ebf63b5) | arg0: android.view.View |  |
| [onEvent](#b72b71a3d936c2e5) | arg0: java.lang.Object |  |
| [postDashFormResponses](#05ff14a72452d42f) | arg0: java.util.List, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String, arg5: boolean |  |
| [transform](#82d229a513caab50) | arg0: java.lang.Object |  |
| [onChanged](#bd3b97426c8f7573) | arg0: java.lang.Object |  |
| [createEngagement](#728c98e05ca49247) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String |  |
| [onChanged](#1bb492910ba3d761) | arg0: java.lang.Object |  |
| [onClick](#935856844e4ad04f) | arg0: android.view.View |  |
| [onLoadWithArgument](#be5968a1a9d79603) | arg0: java.lang.Object |  |
| [onClick](#ff69617c18991d28) | arg0: android.view.View |  |
| [<init>](#f3e635ec0e87a99c) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesBuyerEducationPresenter, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder[] |  |
| [onClick](#1844294c7b3c2cd3) | arg0: android.view.View |  |
| [onClick](#31825268b4716c6a) | arg0: android.view.View |  |
| [onRefresh](#a3b596885141d2b2) |  |  |
| [<init>](#edcfdf6f41c4d80b) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesFormRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#428fb9f3b94ada66) |  | voyagerMarketplacesDashMiniServicesPageForm.337fadead7a0e8884111962771cbe0f0, voyagerMarketplacesDashServicesPageForm.2abf2d4f9653b9de69beddae42e4d5a5, voyagerMarketplacesDashServicesPageForm.d67e89bf3503546694eec906b4a8101a |
| [submitServicesPageFormWithResponses](#f6fd681efc6dd57a) | arg0: java.util.ArrayList, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String, arg3: java.lang.String | MARKETPLACES_SERVICES_PAGES_FORM |
| [onClick](#597aa2c11c836226) | arg0: android.view.View |  |
| [<init>](#dc7a5f7d6569b995) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesSWYNTransformer, arg2: com.linkedin.android.infra.CachedModelStore, arg3: com.linkedin.android.pages.organization.CompanyRepository, arg4: com.linkedin.android.rumclient.RumSessionProvider, arg5: com.linkedin.android.infra.lix.LixHelper, arg6: java.lang.String, arg7: android.os.Bundle |  |
| [<init>](#7478804ea98b35bd) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesShowcaseRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#7ed1520d4834d6d7) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesShowcaseRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#f484d7362e1003fb) |  | voyagerContentcreationDashExternalUrlPreview.cc3614aef0a91da3a3d369fad170cd8f, voyagerOrganizationDashMediaSections.83397e759f96f65daaef1010a373cb9d |
| [<init>](#ce58ad82083c4a30) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesShowcaseRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#741f23e169fff876) |  | MARKETPLACES_SERVICES_MEDIA_SECTIONS |
| [updateMediaSections](#32ed64f4b92c632f) | arg0: java.util.List, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.MediaSection, arg2: int, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String |  |
| [onLoadWithArgument](#c4400b6627121f72) | arg0: java.lang.Object |  |
| [onBind](#b9520c9c9657ff0f) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [<init>](#9e7487d79f5fd4d7) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesViewRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#6f36ada6c2a2cbc3) |  | voyagerMarketplacesDashServicesPageView.32458fb113e544d18df1b12ab504dd99, voyagerMarketplacesDashServicesPageView.65d25c530909db2411dbbf958202fed8, voyagerMarketplacesDashServicesPageView.76231310581aa38e6021966469fec487, voyagerMarketplacesDashServicesPageView.8aedb66ca5d169052ad0d5bba2b9cfae, voyagerMarketplacesDashServicesPageView.91760b3f8c8a3469c2ea631e0f21a0de, voyagerMarketplacesDashSimilarServiceProvidersView.bc291fb61633b32fcd5b314a3d54a028 |
| [fetchServicesPageView](#15e1bef564d0b6ea) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [linkCompany](#6489c338de5843aa) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String | MARKETPLACES_SERVICES_PAGES_FORM |
| [onRefresh](#d698da691d14a6d6) |  |  |
| [onClick](#710fd5dcc9d19c85) | arg0: android.view.View |  |
| [enablePremiumRfsMatching](#38c1e2e0c2b692d1) | arg0: java.lang.String, arg1: boolean | voyagerMarketplacesDashServicesPageForm.ce44e8d9ca526cd6b06bf63c8aac0282 |
| [onLoadWithArgument](#212272cbdb962f26) | arg0: java.lang.Object | MARKETPLACES_MARKETPLACE_REVIEWS |
| [onClick](#24e819131293ad22) | arg0: android.view.View |  |
| [<init>](#5618bb8a569c3c73) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.similarproviders.SimilarServiceProvidersTransformer, arg1: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesViewRepository, arg2: android.os.Bundle, arg3: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg4: java.lang.String |  |
| [<clinit>](#1d0b5863157c2cab) |  |  |
| [getDataBinder](#27cdc98a3d8aa43a) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [internalGetViewDataBinding1$7](#f0b56e5ebdc23c54) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |

<a id="3c38a296ee8217c2"></a>

## getErrorCode

DEX: `classes4.dex`. Return: `int`.

```text
Lcom/linkedin/android/marketplaces/MarketplacesFeatureUtils;->getErrorCode(Ljava/lang/Throwable;)I
```


<a id="be0dc91f41b011f9"></a>

## shouldTrackOopsError

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/marketplaces/MarketplacesFeatureUtils;->shouldTrackOopsError(Lcom/linkedin/android/infra/network/InternetConnectionMonitor;Ljava/lang/Throwable;)Z
```


<a id="edd4d1734f3fe56e"></a>

## buildMarketplaceProjectStatusUpdateRoute

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/marketplaces/MarketplacesRoutes;->buildMarketplaceProjectStatusUpdateRoute(Z)Ljava/lang/String;
```

Central routes: `MARKETPLACES_PROJECT_DETAILS`.

<a id="9fc1c0b2a181026e"></a>

## buildSaveReviewAndNextActionRoute

DEX: `classes4.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/marketplaces/MarketplacesRoutes;->buildSaveReviewAndNextActionRoute()Landroid/net/Uri;
```

Central routes: `MARKETPLACES_DASH_REVIEW_INVITATION_FORM`.

<a id="253c91c505604f13"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/MarketplacesUtils$1;->onClick(Landroid/content/DialogInterface;I)V
```

Central routes: `MARKETPLACES_SERVICES_PAGES_FORM`.
Model declarations: `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/help/linkedin/answer/99576`, `/mysettings/parent-setting/INAPP/urn%3Ali%3AsettingType%3A200004/`, `https://www.linkedin.com/help/linkedin/answer/71493?query=analytics`.

<a id="f807be33488de0ad"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/detour/MarketplaceDetourManager;-><clinit>()V
```

Central routes: `MARKETPLACES_DASH_GENERIC_REQUESTS_FOR_PROPOSALS`.

<a id="f73bbdf8ec577b79"></a>

## getShareMediaLiveData

DEX: `classes4.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/marketplaces/detour/MarketplaceDetourManager;->getShareMediaLiveData(Lorg/json/JSONObject;Z)Landroidx/lifecycle/MutableLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/GenericRequestForProposals$Builder;`. See the model inventory for field types.

<a id="2526ef5b8d5b8e57"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/graphql/MarketplacesGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerContentcreationDashExternalUrlPreview.cc3614aef0a91da3a3d369fad170cd8f`, `voyagerIdentityDashOpenToCards.b8559d680dac2d9072eb39020d28c983`, `voyagerIdentityDashOpenToCards.c014867ff8299583ab51d7af48099d03`, `voyagerIdentityDashProfiles.393d7e5304c99edba21c8247d348fb9b`, `voyagerMarketplacesDashCareerExpertsRateAndReviewQuestions.0eed184db843dd1f50ea6b3328b7d669`, `voyagerMarketplacesDashMarketplaceProjectProposals.91987b03f58064a06b9cd61f8e7c75af`, `voyagerMarketplacesDashMarketplaceProjectProposals.f277a0764ca2d36ce05a2101b18148c5`, `voyagerMarketplacesDashMarketplaceProjectQuestionnaireQuestions.d3d8c7445897491b06a4f79901b3c668`, `voyagerMarketplacesDashMarketplaceProjects.7666573fe888fa835617185caabbdd5c`, `voyagerMarketplacesDashMarketplaceProjects.fb6e610ec36f5c0ff308e14c4d04d24e`, `voyagerMarketplacesDashMarketplaceReviews.af970844bd38b8e282a5db7a683d9b91`, `voyagerMarketplacesDashMarketplaceReviews.da7e066b1bf1e56af03a375787bc45be`, `voyagerMarketplacesDashMarketplacesNavigation.f2e664e390ac1192c2914a6a3366a527`, `voyagerMarketplacesDashMiniServicesPageForm.337fadead7a0e8884111962771cbe0f0`, `voyagerMarketplacesDashMiniServicesPageForm.a4d8af4b934fe23fec4cbb88a362880f`, `voyagerMarketplacesDashProductReviewForm.a50bb8c807f55aa3282c3a3a2aaea18c`, `voyagerMarketplacesDashProjectMessageCards.fe7b454abf3c83bb41e591cf78735b1c`, `voyagerMarketplacesDashProjectMessageSection.e105d576d96656426d674892d7a04a96`, `voyagerMarketplacesDashProposalSubmissionForm.738d8a960735c034c49c0283495b4bc1`, `voyagerMarketplacesDashProposalSubmissionForm.7cf8f01f5a7bcedb339fc15dd38363df`, `voyagerMarketplacesDashReviewInvitationBanner.f6dea9be28b8084562c3d635659e84d9`, `voyagerMarketplacesDashReviewInvitationCards.6ed05dd23a17022a444a2c4b314bd70f`, `voyagerMarketplacesDashReviewInvitationForm.027ce487ba011cc2b47b72ca3954d4b2`, `voyagerMarketplacesDashReviewInvitationForm.052e27ebb32f7b300d3a7a8a5e01075d`, `voyagerMarketplacesDashReviewInvitationForm.73b1833d8a41b00a5a363fe42ac3bd55`, `voyagerMarketplacesDashServiceMarketplaceEngagement.8546859034a35bf70bd2d36aeb28ba18`, `voyagerMarketplacesDashServiceMarketplaceQuestionnaires.22134f5e1c589ce4f52bb4c67519218b`, `voyagerMarketplacesDashServiceMarketplaceRequestDetails.e8b226d15033ea35eaef3651744fbe4f`, `voyagerMarketplacesDashServiceMarketplaceSkills.00da9bbce0718d49e368cd9c54c4d9f8`, `voyagerMarketplacesDashServiceMarketplaceSkills.ed2eb80d47c52ca68174fc3aa3134c26`, `voyagerMarketplacesDashServiceMarketplaceSkills.fcdd38d55ba75d93b63004f861f767aa`, `voyagerMarketplacesDashServicesPageForm.2abf2d4f9653b9de69beddae42e4d5a5`, `voyagerMarketplacesDashServicesPageForm.ce44e8d9ca526cd6b06bf63c8aac0282`, `voyagerMarketplacesDashServicesPageForm.d67e89bf3503546694eec906b4a8101a`, `voyagerMarketplacesDashServicesPageView.65d25c530909db2411dbbf958202fed8`, `voyagerMarketplacesDashServicesPageView.8aedb66ca5d169052ad0d5bba2b9cfae`, `voyagerMarketplacesDashServicesPageView.91760b3f8c8a3469c2ea631e0f21a0de`, `voyagerMarketplacesDashServicesPageView.d7fb55e8ccbbacb9a0bbe8bc65b583fc`, `voyagerMarketplacesDashSimilarServiceProvidersView.bc291fb61633b32fcd5b314a3d54a028`, `voyagerOrganizationDashMediaSections.83397e759f96f65daaef1010a373cb9d`.

<a id="d222be2511f9c6f0"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/graphql/MarketplacesGraphQLClient;-><init>()V
```


<a id="8b23a7f8fe6200a3"></a>

## marketplaceReviewsByReviewee

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/marketplaces/graphql/MarketplacesGraphQLClient;->marketplaceReviewsByReviewee(Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `sortBy` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewSortCriteria;->LAST_MODIFIED_TIME Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewSortCriteria;` | Unknown |
| `count` | `parameter:arg0` | Unknown |
| `marketplaceProviderUrn` | `register:v6` | Unknown |
| `organizationProductUrn` | `register:v7` | Unknown |
| `start` | `register:v5` | Unknown |

Persisted queries: `voyagerMarketplacesDashMarketplaceReviews.af970844bd38b8e282a5db7a683d9b91`.
Response fields: `marketplacesDashMarketplaceReviewsByReviewee`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewSortCriteria;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="8dd262fcd04d5528"></a>

## serviceMarketplaceSkillByGroupingType

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/marketplaces/graphql/MarketplacesGraphQLClient;->serviceMarketplaceSkillByGroupingType(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ServiceSkillsGroupingType;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `serviceSkillsGroupingType` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMarketplacesDashServiceMarketplaceSkills.00da9bbce0718d49e368cd9c54c4d9f8`.
Response fields: `marketplacesDashServiceMarketplaceSkillsByServiceSkillsGroupingType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ServiceMarketplaceSkill;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="71743cca2ba6f32f"></a>

## servicesPageViewByCompany

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/marketplaces/graphql/MarketplacesGraphQLClient;->servicesPageViewByCompany(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `companyUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMarketplacesDashServicesPageView.5f13d73d12206fe1460364e8b1407066`.
Response fields: `marketplacesDashServicesPageViewByCompany`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="91df5d02ada73509"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/opentovolunteer/OpenToVolunteerConfirmationFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/marketplaces/opentovolunteer/OpenToVolunteerConfirmationRepository;)V
```


<a id="f2eb658b43ce9af1"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/marketplaces/opentovolunteer/OpenToVolunteerConfirmationRepository$fetchShowVolunteerJobCollection$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="0b47c23c8f90f70a"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/marketplaces/opentovolunteer/OpenToVolunteerConfirmationRepository$fetchShowVolunteerJobCollection$3$1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="bf0718405e6b7fe2"></a>

## attachGraphQLPemTracking

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ServiceMarketplacePemTracker;->attachGraphQLPemTracking(Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="ad54e982c1f008c0"></a>

## attachPemTracking

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ServiceMarketplacePemTracker;->attachPemTracking(Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/datamanager/DataRequest$Builder;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="c6e65ffd373c9f03"></a>

## fetchGraphQLService

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ServiceMarketplaceSkillRepository;->fetchGraphQLService(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="51bce9b1b8107418"></a>

## fetchSubService

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ServiceMarketplaceSkillRepository;->fetchSubService(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `parentSkill` | `parameter:arg1` | Unknown |
| `excludeServicesWithoutQuestionnaires` | `field:Ljava/lang/Boolean;->TRUE Ljava/lang/Boolean;` | Unknown |
| `sortAlphabetical` | `field:Ljava/lang/Boolean;->TRUE Ljava/lang/Boolean;` | Unknown |

Persisted queries: `voyagerMarketplacesDashServiceMarketplaceSkills.fcdd38d55ba75d93b63004f861f767aa`.
Response fields: `marketplacesDashServiceMarketplaceSkillsByParentSkill`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ServiceMarketplaceSkill;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="404f4996e30687c1"></a>

## handleSelectedTypeAheadItemCacheKey

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/marketplacedetour/ServiceMarketplaceDetourInputFeature;->handleSelectedTypeAheadItemCacheKey(Ljava/lang/String;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="aa30378df45962f2"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProjectDetailsRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProjectDetailsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="f9f856fb24e6dc82"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProjectDetailsRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProjectDetailsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="23c7a4382a1a8edd"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProjectDetailsRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `vanityName` | `register:v1` | Unknown |

Persisted queries: `voyagerMarketplacesDashMarketplaceProjectQuestionnaireQuestions.d3d8c7445897491b06a4f79901b3c668`, `voyagerMarketplacesDashMarketplaceProjects.fb6e610ec36f5c0ff308e14c4d04d24e`.
Response fields: `marketplacesDashMarketplaceProjectQuestionnaireQuestionsByMarketplaceProject`, `marketplacesDashMarketplaceProjectsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProject;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProjectQuestionnaireQuestion;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="18c652b76ec49c48"></a>

## updateMarketplaceProposalStatus

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/marketplaceproject/MarketplaceProposalDetailsRepository;->updateMarketplaceProposalStatus(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalStatus;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalStatus;`. See the model inventory for field types.

<a id="dd86cceac23cc467"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/messageform/MarketplaceMessageFormPresenter$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/restli/common/ErrorResponse;`. See the model inventory for field types.

<a id="dcbc22b588206690"></a>

## updateProposalStatus

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/projectdetails/MarketplaceProjectDetailsFeature;->updateProposalStatus(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalStatus;Ljava/lang/String;)V
```


<a id="f4a592cf4ad5cdb9"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/projects/MarketplaceProjectUtils$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/projectdetails/MarketplaceProjectDetailsFeature;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceProviderRequestsViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/StandardizedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ServiceMarketplaceSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProject;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProjectAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProjectState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProjectState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`. See the model inventory for field types.

<a id="658f2fbe393c6c43"></a>

## withdrawInvitation

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ClientListFeature;->withdrawInvitation(Ljava/lang/String;)V
```

Central routes: `MARKETPLACES_REVIEW_INVITATION_CARDS`.

<a id="72b69718c719cccb"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ClientListRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ClientListRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="7e43252f2db81b1d"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ClientListRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerMarketplacesDashReviewInvitationBanner.f6dea9be28b8084562c3d635659e84d9`, `voyagerMarketplacesDashReviewInvitationCards.6ed05dd23a17022a444a2c4b314bd70f`.
Response fields: `marketplacesDashReviewInvitationBannerByServicesPageVanityName`, `marketplacesDashReviewInvitationCardsByServicesPageVanityName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationBanner;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationCard;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="7ef4c09e6ad28f57"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/InviteToReviewPresenter$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/InviteToReviewViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/EntityLockupViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/StandardizedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceActionDetailsUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceActionV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MessageAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ReviewCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ServiceMarketplaceSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ShareInFeedMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projectdetailsview/MarketplaceProjectDetailsViewSectionsDescription;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projectdetailsview/MarketplaceProjectDetailsViewSectionsProposalsReceived;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProject;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProjectAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposal;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ProjectMessageSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/search/results/services?origin=`, `https://www.linkedin.com/service-marketplace/provider/requests`.

<a id="77381a104b52214b"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewInviteeConfirmationRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewInviteeConfirmationRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="bfb4ebed79e4d482"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewInviteeConfirmationRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `marketplaceReviewUrn` | `register:v3` | Unknown |
| `servicesPageVanityName` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationFormMetadata;->BUILDER Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationFormMetadataBuilder;` | Unknown |

Persisted queries: `voyagerMarketplacesDashReviewInvitationForm.052e27ebb32f7b300d3a7a8a5e01075d`, `voyagerMarketplacesDashReviewInvitationForm.73b1833d8a41b00a5a363fe42ac3bd55`.
Response fields: `marketplacesDashReviewInvitationFormByMarketplaceReviewUrn`, `marketplacesDashReviewInvitationFormByServicesPageVanityName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ReviewInvitationFormMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="83204a6a77f06d32"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewInviteeConfirmationRepository$4;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewInviteeConfirmationRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="39e2fc5c0e87d51d"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewInviteeConfirmationRepository$4;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/ReviewInviteeConfirmationRepository$4;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ShareInFeedMetadata;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`. See the model inventory for field types.

<a id="f41cf8b50ebf63b5"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/MarketplacesRequestForProposalQuestionnairePresenter$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalQuestionnaireFormViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a564588`.

<a id="b72b71a3d936c2e5"></a>

## onEvent

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/MarketplacesRequestForProposalQuestionnairePresenter$5;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalQuestionnaireFormViewData;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/restli/common/ErrorResponse;`. See the model inventory for field types.

<a id="05ff14a72452d42f"></a>

## postDashFormResponses

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalQuestionnaireRepository;->postDashFormResponses(Ljava/util/List;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Z)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="82d229a513caab50"></a>

## transform

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalRelatedServiceDashTransformer;->transform(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/StandardizedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ServiceMarketplaceSkill;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/service-marketplace/projects/`.

<a id="bd3b97426c8f7573"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/businessinquiry/RequestForProposalFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`, `Lcom/linkedin/android/pegasus/gen/restli/common/ErrorResponse;`. See the model inventory for field types.

<a id="728c98e05ca49247"></a>

## createEngagement

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/businessinquiry/RequestForProposalFeature;->createEngagement(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/businessinquiry/RequestForProposalFeature;`. See the model inventory for field types.

<a id="1bb492910ba3d761"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceProviderProposalSubmissionFeature$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProject;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`. See the model inventory for field types.

<a id="935856844e4ad04f"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceProviderProposalSubmissionFragment$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceProviderProposalSubmissionFragment;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceProviderProposalSubmissionViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`. See the model inventory for field types.

<a id="be5968a1a9d79603"></a>

## onLoadWithArgument

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/sellermanagement/MarketplaceServiceRequestsFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="ff69617c18991d28"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicePagesEditMediaEntrypointPresenter$getSubtitleWithLearnMoreSpannableText$clickableSpan$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a737847`.

<a id="f3e635ec0e87a99c"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesBuyerEducationPresenter$attachViewData$2;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesBuyerEducationPresenter;Lcom/linkedin/android/litrackinglib/metric/Tracker;[Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a567616`.

<a id="1844294c7b3c2cd3"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesBuyerEducationPresenter$attachViewData$2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a567616`.

<a id="31825268b4716c6a"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesEducationFragment$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a7433052`.

<a id="a3b596885141d2b2"></a>

## onRefresh

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesFormFeature$1;->onRefresh()Landroidx/lifecycle/LiveData;
```


<a id="edcfdf6f41c4d80b"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesFormRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesFormRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="428fb9f3b94ada66"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesFormRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `source` | `register:v3` | Unknown |
| `companyUrn` | `register:v3` | Unknown |

Persisted queries: `voyagerMarketplacesDashMiniServicesPageForm.337fadead7a0e8884111962771cbe0f0`, `voyagerMarketplacesDashServicesPageForm.2abf2d4f9653b9de69beddae42e4d5a5`, `voyagerMarketplacesDashServicesPageForm.d67e89bf3503546694eec906b4a8101a`.
Response fields: `marketplacesDashMiniServicesPageFormBySource`, `marketplacesDashServicesPageFormByCompany`, `marketplacesDashServicesPageFormByViewer`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/MiniServicesPageForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageForm;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="f6fd681efc6dd57a"></a>

## submitServicesPageFormWithResponses

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesFormRepository;->submitServicesPageFormWithResponses(Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```

Central routes: `MARKETPLACES_SERVICES_PAGES_FORM`.

<a id="597aa2c11c836226"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesPriceRangeFormPresenter$getSubtitleWithLearnMoreSpannableText$clickableSpan$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a569554`, `https://www.linkedin.com/help/linkedin/answer/a7433052`.

<a id="dc7a5f7d6569b995"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesSWYNFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesSWYNTransformer;Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/pages/organization/CompanyRepository;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/infra/lix/LixHelper;Ljava/lang/String;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`. See the model inventory for field types.

<a id="7478804ea98b35bd"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="7ed1520d4834d6d7"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f484d7362e1003fb"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `url` | `register:v4` | Unknown |
| `servicesPageViewUrn` | `register:v4` | Unknown |

Persisted queries: `voyagerContentcreationDashExternalUrlPreview.cc3614aef0a91da3a3d369fad170cd8f`, `voyagerOrganizationDashMediaSections.83397e759f96f65daaef1010a373cb9d`.
Response fields: `contentcreationDashExternalUrlPreviewByUrl`, `organizationDashMediaSectionsByServicesPageView`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ExternalUrlPreview;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MediaSection;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="ce58ad82083c4a30"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository$3;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="741f23e169fff876"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `MARKETPLACES_SERVICES_MEDIA_SECTIONS`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/ServicePageMediaUpsertResponse;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="32ed64f4b92c632f"></a>

## updateMediaSections

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesShowcaseRepository;->updateMediaSections(Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MediaSection;ILcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MediaSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MediaSectionEntityUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MediaSource;`. See the model inventory for field types.

<a id="c4400b6627121f72"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/threading/CommentThreadCursorBasedRepliesProvider$RepliesCursorArguments;`, `Lcom/linkedin/android/conversations/comments/threading/CommentThreadCursorBasedRepliesProvider;`, `Lcom/linkedin/android/conversations/comments/threading/CommentThreadIndexBasedRepliesProvider$RepliesIndexArguments;`, `Lcom/linkedin/android/conversations/comments/threading/CommentThreadIndexBasedRepliesProvider;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewFeature$ServicesPagesViewRequest;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;`. See the model inventory for field types.

<a id="b9520c9c9657ff0f"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/showcase/ServicesPageViewSectionsShowcaseEntryPointViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/showcase/ServicesPageViewSectionsShowcaseViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/EntityLockupViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageViewSectionsShowcaseHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/services/page/`.

<a id="9e7487d79f5fd4d7"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewRepository$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="6f36ada6c2a2cbc3"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerMarketplacesDashServicesPageView.32458fb113e544d18df1b12ab504dd99`, `voyagerMarketplacesDashServicesPageView.65d25c530909db2411dbbf958202fed8`, `voyagerMarketplacesDashServicesPageView.76231310581aa38e6021966469fec487`, `voyagerMarketplacesDashServicesPageView.8aedb66ca5d169052ad0d5bba2b9cfae`, `voyagerMarketplacesDashServicesPageView.91760b3f8c8a3469c2ea631e0f21a0de`, `voyagerMarketplacesDashSimilarServiceProvidersView.bc291fb61633b32fcd5b314a3d54a028`.
Response fields: `marketplacesDashServicesPageViewByProviderViewAsBuyer`, `marketplacesDashServicesPageViewByViewer`, `marketplacesDashSimilarServiceProvidersViewByVanityName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/SimilarServiceProvidersViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="15e1bef564d0b6ea"></a>

## fetchServicesPageView

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewRepository;->fetchServicesPageView(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="6489c338de5843aa"></a>

## linkCompany

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewRepository;->linkCompany(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```

Central routes: `MARKETPLACES_SERVICES_PAGES_FORM`.

<a id="d698da691d14a6d6"></a>

## onRefresh

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/activation/ServicesPageActivationFeature$activationBottomSheetViewDataLiveData$1;->onRefresh()Landroidx/lifecycle/LiveData;
```


<a id="710fd5dcc9d19c85"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/affiliatedcompany/ServicesPagesLinkCompanyPresenter$$ExternalSyntheticLambda2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a565686`.

<a id="38c1e2e0c2b692d1"></a>

## enablePremiumRfsMatching

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/delightfulnav/MarketplaceServiceHubPresenter;->enablePremiumRfsMatching(Ljava/lang/String;Z)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `vanityName` | `register:v6` | Unknown |

Persisted queries: `voyagerMarketplacesDashServicesPageForm.ce44e8d9ca526cd6b06bf63c8aac0282`.
Response fields: `doEnablePremiumRfsMatchingMarketplacesDashServicesPageForm`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="212272cbdb962f26"></a>

## onLoadWithArgument

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ratingandreview/ServicePageReviewSectionFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Central routes: `MARKETPLACES_MARKETPLACE_REVIEWS`.
Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ratingandreview/ServicePageReviewSectionFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/RevieweeUrnUnion$Builder;`. See the model inventory for field types.

<a id="24e819131293ad22"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/showcase/ServicesPagesUrlValidationPresenter$2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a738190`.

<a id="5618bb8a569c3c73"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/similarproviders/SimilarServiceProvidersFeature;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/similarproviders/SimilarServiceProvidersTransformer;Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewRepository;Landroid/os/Bundle;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;)V
```


<a id="1d0b5863157c2cab"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/marketplaces/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="27cdc98a3d8aa43a"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/marketplaces/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="f0b56e5ebdc23c54"></a>

## internalGetViewDataBinding1$7

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/marketplaces/view/DataBinderMapperImpl;->internalGetViewDataBinding1$7(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```
