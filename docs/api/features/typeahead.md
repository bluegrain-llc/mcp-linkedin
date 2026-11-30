# typeahead: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onChanged](#8c6fede6a36a3894) | arg0: java.lang.Object |  |
| [writeModelToCache](#2c39af2bb06419a3) | arg0: com.linkedin.android.pegasus.gen.collection.CollectionTemplate, arg1: java.lang.String, arg2: boolean |  |
| [onChanged](#7bd74acfbb20d3e7) | arg0: java.lang.Object |  |
| [onClick](#9ec2328549b805bb) | arg0: android.view.View |  |
| [onViewCreated](#4f4e58a467e85485) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#db9c75c87e697fbf) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: int |  |
| [<init>](#908b8e3a5304d98b) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: int |  |
| [<init>](#148fa8d05927cf5c) | arg0: java.lang.String, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: int |  |
| [<init>](#a52603f84e17929f) | arg0: java.lang.String, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String |  |
| [getDataManagerRequest](#f786489cc63e7431) |  |  |
| [<init>](#81febddf9b82cda5) | arg0: com.linkedin.android.typeahead.TypeaheadRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.typeahead.TypeaheadRouteParams, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadQueryForInput, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#dab40e3fc3206851) | arg0: com.linkedin.android.typeahead.TypeaheadRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadQueryForInput, arg5: com.linkedin.android.typeahead.TypeaheadRouteParams, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: int |  |
| [getDataManagerRequest](#d9b2fedefb565576) |  | voyagerSearchDashReusableTypeahead.084eba793a2c9d482499a368edb60bcc, voyagerSearchDashReusableTypeahead.d46122f8b838c0f693a4151fee4183e3 |
| [<init>](#cefc08f1f1625e44) | arg0: int, arg1: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg2: com.linkedin.android.datamanager.DataManager, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.Object, arg5: java.lang.Object |  |
| [<init>](#f2cdc0a8428f7282) | arg0: com.linkedin.android.profile.components.browsemap.ProfileBrowseMapRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#9454a891a7b59730) | arg0: com.linkedin.android.profile.components.view.ProfileComponentRepositoryImpl, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.tetris.ProfileViewModelResponseUseCase, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#5912a0953f082849) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.RecommendationInitiationContext, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#ba22303bc67f1994) | arg0: com.linkedin.android.profile.edit.treasury.TreasuryItemRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#879eb5b042e58bf6) | arg0: com.linkedin.android.profile.edit.treasury.TreasuryItemRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.treasury.TreasuryMediaForCreate, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#baf15077cf985938) | arg0: com.linkedin.android.search.starter.news.SearchNewsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.lang.String, arg6: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [<init>](#ed3b69546f5b03ec) | arg0: com.linkedin.android.sharing.framework.UGCPostRepositoryImpl, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.ShareForCreate, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.util.Set, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#9d89c3121d3f325f) | arg0: com.linkedin.android.sharing.framework.UGCPostRepositoryImpl, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.ShareForUpdateWithId, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.util.Set, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#c735e17e79287262) | arg0: com.linkedin.android.sharing.pages.preview.UrlPreviewRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#5c684bce7868c1f5) | arg0: com.linkedin.android.typeahead.TypeaheadRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.typeahead.TypeaheadRouteParams, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadQueryForInput, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#a9614a6b4f3246e3) | arg0: com.linkedin.android.typeahead.TypeaheadRouteParams, arg1: com.linkedin.android.typeahead.sharing.TypeaheadSharingMentionsRepository, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [<init>](#cae30b4efea09dd7) | arg0: com.linkedin.android.typeahead.cluster.TypeaheadClusterRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.ArrayList, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.typeahead.TypeaheadRouteParams |  |
| [<init>](#c411bd3920a577d3) | arg0: java.util.List, arg1: com.linkedin.android.profile.components.VerificationsComponentRepositoryImpl, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.InlineVerificationUseCase, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: java.lang.String |  |
| [getDataManagerRequest](#de783f6cc92eb3e5) |  | voyagerContentcreationDashShares.14eb3970f345c9c1128e0d57197cbf55, voyagerContentcreationDashShares.b204104430581f83625ea92a74bf7aa4, voyagerIdentityDashInlineVerification.699f5cdaaa81b813e0df83bd1bcde990, voyagerIdentityDashProfileEditFormPages.174c17540c01e2b44a2d622dd77baa46, voyagerIdentityDashProfileEditFormPages.f80676fda0cbd0988531d04407946767, voyagerIdentityDashProfileTreasuryMedia.f1aa7e24f18d82ca20241a522059cd43, voyagerIdentityDashProfileViewModelResponses.0f5617224b0230fd1a504119c4ef666f, voyagerIdentityDashProfiles.f35bfc1b003ef672ba4015c0c74e2e72, voyagerNewsDashStorylines.b8fc87e4fa77a8c6ed874a631f01416e, voyagerSearchDashReusableClusteredTypeahead.f7a1c854dcff3faab0f3acd0a13c5001, voyagerSearchDashReusableTypeahead.c162aca483265abbf2b7e777ef691f78, voyagerSearchDashSharing.1d0bb4f9645f6fd900da9443b7ebda15, voyagerSocialDashSocialDetails.6a3e4cffc9533cf974f128331d066042 |
| [fetchTypeaheadResults](#0ceb50df58a1861e) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.typeahead.TypeaheadRouteParams, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadQueryForInput |  |
| [fetchTypeaheadSelectedItems](#5f6c2878410deaa9) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [fetchTypeaheadSelectedItemsFromCache](#5b2804b5216081f7) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [onLoadWithArgument](#b7ad59f0ed026ed0) | arg0: java.lang.Object |  |
| [onLoadWithArgument](#9ecbc7a974090253) | arg0: java.lang.Object |  |
| [onLoadWithArgument](#9218c5b16da4f4fb) | arg0: java.lang.Object |  |
| [fetchReviewerRecommendations](#09555ed4c42d66a4) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchSingleTypeTypeaheadResults](#89b0ded307b507d9) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.typeahead.TypeaheadRouteParams, arg2: java.lang.String |  |
| [<clinit>](#0eca30b863deca70) |  |  |
| [getDataBinder](#a35ef2131ee6259a) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="8c6fede6a36a3894"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadFeatureImpl$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/hiring/applicants/JobApplicantSendRejectionEmailViewData;`, `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/DigitalMediaConference;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeeting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProviderType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/HandleState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/MemberHandle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gifting/PremiumGiftingModule;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/batch/BatchCreate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CreateIdEntityStatus;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/Transcript$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="2c39af2bb06419a3"></a>

## writeModelToCache

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadFeatureImpl;->writeModelToCache(Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;Ljava/lang/String;Z)V
```


<a id="7bd74acfbb20d3e7"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadFragment$$ExternalSyntheticLambda7;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Container;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareboxExperience;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/KnowledgeCardV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterCollectionMetadata$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchFilterValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchItemUnion;`, `Lcom/linkedin/android/pegasus/gen/alerts/fe/GlobalAlertActionAttributes;`, `Lcom/linkedin/android/pegasus/gen/alerts/fe/GlobalAlertActionType;`, `Lcom/linkedin/android/pegasus/gen/alerts/fe/GlobalAlertLinkActionAnchorUrlKey;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/search/reusablesearch/entityresults/SearchEntityResultInteractionData;`, `Lcom/linkedin/android/settings/GlobalAlertActionViewData;`, `Lcom/linkedin/android/sharing/compose/dash/ShareData;`, `Lcom/linkedin/android/sharing/framework/DetourPreviewViewData;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`, `Lcom/linkedin/android/sharing/pages/preview/PreviewFeature;`. See the model inventory for field types.

<a id="9ec2328549b805bb"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadFragment$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`, `Lcom/linkedin/android/search/workflowtracker/WorkflowTrackerBottomSheetFragment;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/130322`, `https://www.linkedin.com/help/linkedin/ask/PMJ`, `https://www.linkedin.com/legal/professional-community-policies`.

<a id="4f4e58a467e85485"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/typeahead/TypeaheadFragment;`. See the model inventory for field types.

<a id="db9c75c87e697fbf"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;I)V
```


<a id="908b8e3a5304d98b"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;I)V
```


<a id="148fa8d05927cf5c"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="a52603f84e17929f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="f786489cc63e7431"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/GuiderPrompt;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/Occasion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingTypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`. See the model inventory for field types.

<a id="81febddf9b82cda5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$6;-><init>(Lcom/linkedin/android/typeahead/TypeaheadRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/typeahead/TypeaheadRouteParams;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadQueryForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="dab40e3fc3206851"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$6;-><init>(Lcom/linkedin/android/typeahead/TypeaheadRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadQueryForInput;Lcom/linkedin/android/typeahead/TypeaheadRouteParams;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="d9b2fedefb565576"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$6;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `types` | `register:v0` | Unknown |

Persisted queries: `voyagerSearchDashReusableTypeahead.084eba793a2c9d482499a368edb60bcc`, `voyagerSearchDashReusableTypeahead.d46122f8b838c0f693a4151fee4183e3`.
Response fields: `searchDashReusableTypeaheadByBlended`, `searchDashReusableTypeaheadByMultiTypes`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/typeahead/TypeaheadRepository$6;`. See the model inventory for field types.

<a id="cefc08f1f1625e44"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(ILcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/Object;Ljava/lang/Object;)V
```


<a id="f2cdc0a8428f7282"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/profile/components/browsemap/ProfileBrowseMapRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="9454a891a7b59730"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/profile/components/view/ProfileComponentRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponseUseCase;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="5912a0953f082849"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/RecommendationInitiationContext;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="ba22303bc67f1994"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/profile/edit/treasury/TreasuryItemRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="879eb5b042e58bf6"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/profile/edit/treasury/TreasuryItemRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMediaForCreate;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="baf15077cf985938"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/search/starter/news/SearchNewsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)V
```


<a id="ed3b69546f5b03ec"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/sharing/framework/UGCPostRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareForCreate;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="9d89c3121d3f325f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/sharing/framework/UGCPostRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareForUpdateWithId;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="c735e17e79287262"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/sharing/pages/preview/UrlPreviewRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="5c684bce7868c1f5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/typeahead/TypeaheadRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/typeahead/TypeaheadRouteParams;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadQueryForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="a9614a6b4f3246e3"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/typeahead/TypeaheadRouteParams;Lcom/linkedin/android/typeahead/sharing/TypeaheadSharingMentionsRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="cae30b4efea09dd7"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Lcom/linkedin/android/typeahead/cluster/TypeaheadClusterRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/typeahead/TypeaheadRouteParams;)V
```


<a id="c411bd3920a577d3"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;-><init>(Ljava/util/List;Lcom/linkedin/android/profile/components/VerificationsComponentRepositoryImpl;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerificationUseCase;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="de783f6cc92eb3e5"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository$9;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `keywords` | `register:v8` | Unknown |
| `prependEntityUrns` | `register:v3` | Unknown |
| `nonMemberActorUrn` | `register:v12` | Unknown |
| `clusters` | `register:v10` | Unknown |
| `ids` | `register:v9` | Unknown |
| `resourceKey` | `toString(register:v9)` | Unknown |
| `sectionUrn` | `register:v1` | Unknown |
| `profileEntityUrn` | `toString(register:v9)` | Unknown |
| `profileEditFormType` | `register:v0` | Unknown |
| `recommendationInitiationContext` | `build(register:v1)` | Unknown |
| `profileEditFormType` | `register:v10` | Unknown |
| `contextUrn` | `valueOf(register:v8)` | Unknown |
| `profileUrn` | `register:v0` | Unknown |
| `start` | `register:v1` | Unknown |
| `companyUrn` | `register:v11` | Unknown |
| `formElementInputs` | `register:v7` | Unknown |
| `type` | `register:v0` | Unknown |
| `filterQuery` | `register:v2` | Unknown |

Persisted queries: `voyagerContentcreationDashShares.14eb3970f345c9c1128e0d57197cbf55`, `voyagerContentcreationDashShares.b204104430581f83625ea92a74bf7aa4`, `voyagerIdentityDashInlineVerification.699f5cdaaa81b813e0df83bd1bcde990`, `voyagerIdentityDashProfileEditFormPages.174c17540c01e2b44a2d622dd77baa46`, `voyagerIdentityDashProfileEditFormPages.f80676fda0cbd0988531d04407946767`, `voyagerIdentityDashProfileTreasuryMedia.f1aa7e24f18d82ca20241a522059cd43`, `voyagerIdentityDashProfileViewModelResponses.0f5617224b0230fd1a504119c4ef666f`, `voyagerIdentityDashProfiles.f35bfc1b003ef672ba4015c0c74e2e72`, `voyagerNewsDashStorylines.b8fc87e4fa77a8c6ed874a631f01416e`, `voyagerSearchDashReusableClusteredTypeahead.f7a1c854dcff3faab0f3acd0a13c5001`, `voyagerSearchDashReusableTypeahead.c162aca483265abbf2b7e777ef691f78`, `voyagerSearchDashSharing.1d0bb4f9645f6fd900da9443b7ebda15`, `voyagerSocialDashSocialDetails.6a3e4cffc9533cf974f128331d066042`.
Response fields: `createContentcreationDashShares`, `deleteIdentityDashProfileTreasuryMedia`, `doDeleteProfileEntityV2IdentityDashProfileEditFormPages`, `identityDashInlineVerificationByEligibility`, `identityDashProfileEditFormPagesByRecommendationInitiationContext`, `identityDashProfileViewModelResponsesByUseCase`, `identityDashProfilesByBrowsemap`, `newsDashStorylinesByTopStories`, `searchDashReusableClusteredTypeaheadByEmptyClusteredQuery`, `searchDashReusableTypeaheadByEmptyQuery`, `searchDashSharingByBlended`, `updateContentcreationDashShares`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/IngestedContentAuthorizedEntityForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/IngestedContentAuthorizedEntityUnionForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Share;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/BrowsemapUpsellInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerification;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPageSaveResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/RecommendationInitiationContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/RecommendationInitiationContextForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Storyline;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadQueryForInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadClusterViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="0ceb50df58a1861e"></a>

## fetchTypeaheadResults

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository;->fetchTypeaheadResults(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/typeahead/TypeaheadRouteParams;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadQueryForInput;)Landroidx/lifecycle/LiveData;
```


<a id="5f6c2878410deaa9"></a>

## fetchTypeaheadSelectedItems

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository;->fetchTypeaheadSelectedItems(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="5b2804b5216081f7"></a>

## fetchTypeaheadSelectedItemsFromCache

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/typeahead/TypeaheadRepository;->fetchTypeaheadSelectedItemsFromCache(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="b7ad59f0ed026ed0"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/typeahead/assessments/TypeaheadSkillAssessmentSearchFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="9ecbc7a974090253"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/typeahead/cluster/TypeaheadClusterFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="9218c5b16da4f4fb"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/typeahead/pages/TypeaheadPagesFollowFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="09555ed4c42d66a4"></a>

## fetchReviewerRecommendations

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/typeahead/premium/TypeaheadInterviewPrepRepository;->fetchReviewerRecommendations(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="89b0ded307b507d9"></a>

## fetchSingleTypeTypeaheadResults

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/typeahead/sharing/TypeaheadSharingMentionsRepository;->fetchSingleTypeTypeaheadResults(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/typeahead/TypeaheadRouteParams;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="0eca30b863deca70"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/typeahead/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="a35ef2131ee6259a"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/typeahead/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
