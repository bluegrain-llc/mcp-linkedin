# props: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#e8b6951b0b4df9fe) | arg0: com.linkedin.android.props.AppreciationRepository, arg1: com.linkedin.android.props.AppreciationAggregateTransformer, arg2: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg3: com.linkedin.android.props.utils.AppreciationModelUtils, arg4: java.lang.String |  |
| [onCreate](#25421fe686103640) | arg0: android.os.Bundle |  |
| [<init>](#22c6ef3d6e709e76) | arg0: com.linkedin.android.news.storyline.StorylineRepository, arg1: com.linkedin.android.news.StorylineCarouselRequestArgument, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#f443884ddee93232) | arg0: com.linkedin.android.premium.value.interviewhub.QuestionsRepository, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance | voyagerPremiumDashAssessmentQuestions.f897e391a88e17246d792c28a5e45554, voyagerPremiumDashInterviewPrepLearningContent.59310ba1ba1b7eb31f741a7c9a32e01c |
| [<init>](#8bc9fa76e71fe7cb) | arg0: com.linkedin.android.props.AppreciationRepository, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.pegasus.gen.collection.CollectionTemplate, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: java.util.List, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [<init>](#fe00eb4baa8bd9fc) | arg0: java.lang.String, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg2: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg3: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg4: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg5: com.linkedin.android.home.navpanel.HomeNavPanelRepository, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getAggregateRequestBuilder](#6a52dbee063b0f44) |  | MINIPROFILE, MUX |
| [parseAggregateResponse](#aa19aae10dc23662) | arg0: java.util.Map | MINIPROFILE |
| [<init>](#50b3902e7ce75a98) | arg0: com.linkedin.android.datamanager.DataManager, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: int |  |
| [<init>](#e883df14a7864db9) | arg0: com.linkedin.android.datamanager.DataManager, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: int, arg4: boolean |  |
| [<init>](#9f684976ce39133e) | arg0: com.linkedin.android.hiring.applicants.JobApplicationRepository, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#df14319b0b3a38c1) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: org.json.JSONObject |  |
| [<init>](#6d2aee55a5bcc83e) | arg0: com.linkedin.android.props.AppreciationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#7afe17e7060274ed) |  | PROFILE_DASH_TREASURY_MEDIA, PROPS_APPRECIATION_CREATE, RELATIONSHIPS_MYNETWORK_NOTIFICATIONS |
| [<init>](#63d7cf5c926250a9) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.Object, arg4: int |  |
| [<init>](#7c50caed066d6203) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [<init>](#50eff820faa38d69) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.gen.common.JsonModel |  |
| [<init>](#a29fc5bb5b807fac) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.verification.entra.EntraVerificationRepository, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#677afbde6a72ffb5) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.ArrayList |  |
| [<init>](#bac6c17f31291d2c) | arg0: com.linkedin.android.profile.edit.selfid.SelfIdRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String |  |
| [<init>](#8798c43f8fa7c52d) | arg0: com.linkedin.android.props.AppreciationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [<init>](#8e66842d7b5d6d1f) | arg0: com.linkedin.android.publishing.reader.ArticleReaderRepository$FirstPartyArticleArgs, arg1: com.linkedin.android.publishing.reader.ArticleReaderRepositoryImpl, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String, arg4: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [<init>](#04e235fdcf703be2) | arg0: com.linkedin.android.publishing.reader.ArticleReaderRepositoryImpl, arg1: com.linkedin.android.publishing.reader.ArticleReaderRepository$FirstPartyArticleRemoveMentionArgs, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#3fe1b27320452222) | arg0: com.linkedin.android.publishing.reader.sponsored.PublishingLeadGenFormRepositoryImpl, arg1: com.linkedin.android.publishing.reader.sponsored.FetchLeadGenFormArgs, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#50529a79f07d1fb1) | arg0: com.linkedin.android.publishing.series.newsletter.ContentSeriesRepositoryImpl, arg1: com.linkedin.android.publishing.series.newsletter.ContentSeriesRepository$NewsletterArgs, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [<init>](#2122a07c91e5bfb1) | arg0: com.linkedin.android.revenue.leadgenform.LeadGenFormRepository, arg1: java.lang.String, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#4fae442632ab5117) | arg0: com.linkedin.android.revenue.leadgenform.LeadGenWorkEmailConsentRepository, arg1: java.lang.String, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#25a7357ee8c2181c) | arg0: com.linkedin.android.search.reusablesearch.SearchFrameworkRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn |  |
| [<init>](#e432613a6f304401) | arg0: com.linkedin.android.search.starter.home.SearchHomeRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#ce63f708f8246215) | arg0: com.linkedin.android.settings.GlobalAlertsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject |  |
| [<init>](#f7499b5533822389) | arg0: com.linkedin.android.sharing.pages.afterpost.AfterPostNBARepository, arg1: org.json.JSONObject, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#57db1f082e88c430) | arg0: com.linkedin.android.sharing.pages.polldetour.PollRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.PollInputForInput, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#77fa0e01a262902c) |  | LAUNCH_ALERT, PROFILE_DASH_PROFILE_COMPONENTS, PROFILE_DASH_SELF_IDENTIFICATION_SWITCH_CONTROLS, voyagerFeedDashLeadGenForm.108af2194f606193af3ef35cb028a793, voyagerFeedDashPollsPollSummary.10244461333ea4d87e8177aa97aebc24, voyagerIdentityDashPhotoFrameBanner.2f0e3ae04fad31b8d32a721080f51799, voyagerIdentityDashProductFormSection.581ede8f04d41194e8c6236bdd29c910, voyagerIdentityDashProfilePhotoFrames.8d27e9e31d101e3c14cc60fc5e618cfe, voyagerIdentityDashSelfIdentificationControls.b2983f439b83c8fbaee074e18f99f202, voyagerJobsDashSkillAssessmentCards.434758f786193929e474937fb0d0762f, voyagerPublishingDashFirstPartyArticles.5ca1ba5b3c0da852e73e531a6032859c, voyagerPublishingDashFirstPartyArticles.92d6a933d82b9942668672461f32f037, voyagerRelationshipsDashMemberRelationships.08b9ab0a91c0dafcb65a2c0402d6a033 |
| [onNetworkResult](#cb161dd2739e8b74) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [<init>](#39ba4683a02d1d35) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.Urn |  |
| [<init>](#c5eab612ba114524) | arg0: com.linkedin.android.props.AppreciationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn |  |
| [getDataManagerRequest](#99441ff4faee77ef) |  | PROFILE_DASH |
| [access$000](#8ccd578ac29e2f0c) | arg0: com.linkedin.android.props.AppreciationRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn | PROPS_APPRECIATION_TEMPLATE |
| [createAppreciationDash](#9767dc23286767c1) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.util.List, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.gen.common.Urn |  |
| [fetchAppreciationAggregateResponse](#03f1647a1f9c4767) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.gen.collection.CollectionTemplate, arg2: java.util.ArrayList, arg3: com.linkedin.android.pegasus.gen.common.Urn |  |
| [<clinit>](#6591796fc508503d) |  | voyagerIdentityDashEdgeSettings.86a19f30478bb2123cc8e32fe0ca5084, voyagerPropsDashPropsHomeCards.1342047b9e6821a1c44239ee51cdd758, voyagerPropsDashPropsHomeCards.676b0ef29782c8cb429cd3c9a657ee78, voyagerPropsDashPropsHomeCards.a08330d27cf3507e61c6358686e18326 |
| [<init>](#c0683e9e51a80f10) |  |  |
| [<clinit>](#1bdd2bf693cb4ed6) |  |  |
| [getDataBinder](#962cca385084d843) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="e8b6951b0b4df9fe"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationAwardFeature;-><init>(Lcom/linkedin/android/props/AppreciationRepository;Lcom/linkedin/android/props/AppreciationAggregateTransformer;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/props/utils/AppreciationModelUtils;Ljava/lang/String;)V
```


<a id="25421fe686103640"></a>

## onCreate

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationFragment;->onCreate(Landroid/os/Bundle;)V
```


<a id="22c6ef3d6e709e76"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$1;-><init>(Lcom/linkedin/android/news/storyline/StorylineRepository;Lcom/linkedin/android/news/StorylineCarouselRequestArgument;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="f443884ddee93232"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$1;-><init>(Lcom/linkedin/android/premium/value/interviewhub/QuestionsRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `question` | `parameter:arg2` | Unknown |
| `assessmentQuestionUrn` | `parameter:arg2` | Unknown |

Persisted queries: `voyagerPremiumDashAssessmentQuestions.f897e391a88e17246d792c28a5e45554`, `voyagerPremiumDashInterviewPrepLearningContent.59310ba1ba1b7eb31f741a7c9a32e01c`.
Response fields: `premiumDashAssessmentQuestionsById`, `premiumDashInterviewPrepLearningContentByQuestion`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/Question;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/InterviewPrepLearningContent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="8bc9fa76e71fe7cb"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$1;-><init>(Lcom/linkedin/android/props/AppreciationRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)V
```


<a id="fe00eb4baa8bd9fc"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/home/navpanel/HomeNavPanelRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="6a52dbee063b0f44"></a>

## getAggregateRequestBuilder

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/props/AppreciationRepository$1;->getAggregateRequestBuilder()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```

Central routes: `MINIPROFILE`, `MUX`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/me/AppreciationTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`. See the model inventory for field types.

<a id="aa19aae10dc23662"></a>

## parseAggregateResponse

DEX: `classes6.dex`. Return: `com.linkedin.android.infra.AggregateResponse`.

```text
Lcom/linkedin/android/props/AppreciationRepository$1;->parseAggregateResponse(Ljava/util/Map;)Lcom/linkedin/android/infra/AggregateResponse;
```

Central routes: `MINIPROFILE`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="50b3902e7ce75a98"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$2;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="e883df14a7864db9"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$2;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;IZ)V
```


<a id="9f684976ce39133e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$2;-><init>(Lcom/linkedin/android/hiring/applicants/JobApplicationRepository;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="df14319b0b3a38c1"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$2;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/json/JSONObject;)V
```


<a id="6d2aee55a5bcc83e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$2;-><init>(Lcom/linkedin/android/props/AppreciationRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="7afe17e7060274ed"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/props/AppreciationRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PROFILE_DASH_TREASURY_MEDIA`, `PROPS_APPRECIATION_CREATE`, `RELATIONSHIPS_MYNETWORK_NOTIFICATIONS`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="63d7cf5c926250a9"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/Object;I)V
```


<a id="7c50caed066d6203"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)V
```


<a id="50eff820faa38d69"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/JsonModel;)V
```


<a id="a29fc5bb5b807fac"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/verification/entra/EntraVerificationRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="677afbde6a72ffb5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/ArrayList;)V
```


<a id="bac6c17f31291d2c"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="8798c43f8fa7c52d"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/props/AppreciationRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)V
```


<a id="8e66842d7b5d6d1f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/publishing/reader/ArticleReaderRepository$FirstPartyArticleArgs;Lcom/linkedin/android/publishing/reader/ArticleReaderRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)V
```


<a id="04e235fdcf703be2"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/publishing/reader/ArticleReaderRepositoryImpl;Lcom/linkedin/android/publishing/reader/ArticleReaderRepository$FirstPartyArticleRemoveMentionArgs;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="3fe1b27320452222"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/publishing/reader/sponsored/PublishingLeadGenFormRepositoryImpl;Lcom/linkedin/android/publishing/reader/sponsored/FetchLeadGenFormArgs;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="50529a79f07d1fb1"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/publishing/series/newsletter/ContentSeriesRepositoryImpl;Lcom/linkedin/android/publishing/series/newsletter/ContentSeriesRepository$NewsletterArgs;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="2122a07c91e5bfb1"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/revenue/leadgenform/LeadGenFormRepository;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="4fae442632ab5117"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/revenue/leadgenform/LeadGenWorkEmailConsentRepository;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="25a7357ee8c2181c"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```


<a id="e432613a6f304401"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/search/starter/home/SearchHomeRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="ce63f708f8246215"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/settings/GlobalAlertsRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;)V
```


<a id="f7499b5533822389"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/sharing/pages/afterpost/AfterPostNBARepository;Lorg/json/JSONObject;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="57db1f082e88c430"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;-><init>(Lcom/linkedin/android/sharing/pages/polldetour/PollRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PollInputForInput;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="77fa0e01a262902c"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `categoryFilter` | `register:v12` | Unknown |
| `count` | `register:v1` | Unknown |
| `start` | `register:v2` | Unknown |
| `pollInput` | `register:v8` | Unknown |
| `memberRelationshipUrn` | `toString(register:v9)` | Unknown |
| `email` | `register:v8` | Unknown |
| `articleUrn` | `field:Lcom/linkedin/android/publishing/reader/ArticleReaderRepository$FirstPartyArticleRemoveMentionArgs;->articleUrn Ljava/lang/String;` | Unknown |
| `inputUrl` | `register:v1` | Unknown |
| `needTranslation` | `register:v12` | Unknown |
| `targetLocale` | `register:v4` | Unknown |
| `inputStart` | `register:v2` | Unknown |
| `inputCount` | `register:v7` | Unknown |
| `vieweeProfileUrn` | `toString(register:v9)` | Unknown |
| `formElementInputs` | `toFormElementInputForInputList(register:v9)` | Unknown |

Central routes: `LAUNCH_ALERT`, `PROFILE_DASH_PROFILE_COMPONENTS`, `PROFILE_DASH_SELF_IDENTIFICATION_SWITCH_CONTROLS`.
Persisted queries: `voyagerFeedDashLeadGenForm.108af2194f606193af3ef35cb028a793`, `voyagerFeedDashPollsPollSummary.10244461333ea4d87e8177aa97aebc24`, `voyagerIdentityDashPhotoFrameBanner.2f0e3ae04fad31b8d32a721080f51799`, `voyagerIdentityDashProductFormSection.581ede8f04d41194e8c6236bdd29c910`, `voyagerIdentityDashProfilePhotoFrames.8d27e9e31d101e3c14cc60fc5e618cfe`, `voyagerIdentityDashSelfIdentificationControls.b2983f439b83c8fbaee074e18f99f202`, `voyagerJobsDashSkillAssessmentCards.434758f786193929e474937fb0d0762f`, `voyagerPublishingDashFirstPartyArticles.5ca1ba5b3c0da852e73e531a6032859c`, `voyagerPublishingDashFirstPartyArticles.92d6a933d82b9942668672461f32f037`, `voyagerRelationshipsDashMemberRelationships.08b9ab0a91c0dafcb65a2c0402d6a033`.
Response fields: `doCreatePollFeedDashPollsPollSummary`, `doRemoveMentionsPublishingDashFirstPartyArticles`, `doUpdateWorkEmailFeedDashLeadGenForm`, `identityDashPhotoFrameBannerByPhotoFrameBanner`, `identityDashProductFormSectionByFormElementInputs`, `identityDashProfilePhotoFramesAll`, `identityDashSelfIdentificationControls`, `jobsDashSkillAssessmentCardsByCategory`, `publishingDashFirstPartyArticlesByUrl`, `relationshipsDashMemberRelationshipsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PromptResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollSummary;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PhotoFrameBanner;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfilePhotoFrame;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/selfid/SelfIdentificationControlsPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SkillAssessmentCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SkillAssessmentCardsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/publishing/reader/ArticleReaderRepository$FirstPartyArticleArgs;`, `Lcom/linkedin/android/publishing/reader/sponsored/FetchLeadGenFormArgs;`. See the model inventory for field types.

<a id="cb161dd2739e8b74"></a>

## onNetworkResult

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$3;->onNetworkResult(Lcom/linkedin/android/architecture/data/Resource;)V
```


<a id="39ba4683a02d1d35"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$4;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```


<a id="c5eab612ba114524"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/AppreciationRepository$4;-><init>(Lcom/linkedin/android/props/AppreciationRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```


<a id="99441ff4faee77ef"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/props/AppreciationRepository$4;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/me/AppreciationTemplate;`, `Lcom/linkedin/android/props/AppreciationRepository$4;`. See the model inventory for field types.

<a id="8ccd578ac29e2f0c"></a>

## access$000

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/props/AppreciationRepository;->access$000(Lcom/linkedin/android/props/AppreciationRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;)Ljava/lang/String;
```

Central routes: `PROPS_APPRECIATION_TEMPLATE`.

<a id="9767dc23286767c1"></a>

## createAppreciationDash

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/props/AppreciationRepository;->createAppreciationDash(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/List;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/LiveData;
```


<a id="03f1647a1f9c4767"></a>

## fetchAppreciationAggregateResponse

DEX: `classes6.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/props/AppreciationRepository;->fetchAppreciationAggregateResponse(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;Ljava/util/ArrayList;Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/MediatorLiveData;
```


<a id="6591796fc508503d"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/graphql/PropsGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerIdentityDashEdgeSettings.86a19f30478bb2123cc8e32fe0ca5084`, `voyagerPropsDashPropsHomeCards.1342047b9e6821a1c44239ee51cdd758`, `voyagerPropsDashPropsHomeCards.676b0ef29782c8cb429cd3c9a657ee78`, `voyagerPropsDashPropsHomeCards.a08330d27cf3507e61c6358686e18326`.

<a id="c0683e9e51a80f10"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/graphql/PropsGraphQLClient;-><init>()V
```


<a id="1bdd2bf693cb4ed6"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/props/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="962cca385084d843"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/props/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
