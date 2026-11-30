# assessments: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [getDataManagerRequest](#e7703fda7cebd350) |  |  |
| [<clinit>](#28893c5390ed1266) |  | ASSESSMENTS_BY_CATEGORY, PROFILE, RECOMMENDED_ASSESSMENTS |
| [neptuneJobsPreferencesApplicationPreferences](#e965a0cfd918cbc0) |  |  |
| [neptuneSkillAssessmentsIntro](#d782be473483755c) |  |  |
| [onChanged](#5064a94ee4ee3741) | arg0: java.lang.Object |  |
| [<init>](#ad3764e2b39a6b7e) | arg0: com.linkedin.android.forms.FormsSavedState, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: com.linkedin.android.assessments.screeningquestion.PostApplyScreeningQuestionsRepository, arg4: com.linkedin.android.careers.joblist.JobListRepository, arg5: com.linkedin.android.careers.shared.requestconfig.RequestConfigProvider, arg6: android.os.Bundle, arg7: com.linkedin.android.assessments.screeningquestion.PostApplyScreeningQuestionsTransformer, arg8: com.linkedin.android.careers.nba.NextBestActionPreScreeningQuestionsTransformer |  |
| [getLearnMoreAndApplicationSettings](#56b437901f676854) |  |  |
| [invokeSuspend](#d7490e8bfcb06fef) | arg0: java.lang.Object |  |
| [onCreate](#255474b66f62d77e) | arg0: android.os.Bundle |  |
| [onClick](#2e07ea3f52477ee2) | arg0: android.view.View |  |
| [onClick](#03ad80c879fc88ac) | arg0: android.view.View |  |
| [submitQuestionsAndSettings](#c1f1044579d18276) |  |  |
| [getDataManagerRequest](#a424bb3386b1eda0) |  | voyagerJobsDashAssessmentsTalentQuestionRecommendations.8e7cccef751d6c803fc216075d26a506, voyagerJobsDashAssessmentsTalentQuestions.5a3146520dd81f3f8bf5a9f6d46d147c |
| [getDataManagerRequest](#c9a0032b6f2709ee) |  | voyagerJobsDashAssessmentsTalentAssessmentsSettings.016c7d216fa822bd2ea815fe9596aef0, voyagerJobsDashAssessmentsTalentQuestionRecommendations.1b5b9d0a5ceda67bcd04496a7420ed93, voyagerJobsDashAssessmentsTalentQuestionTemplates.6fe86a72c239c48aceab4aa2d18c3430, voyagerJobsDashAssessmentsTalentQuestionTemplates.c3d55d866cec6bd9eb7420ae83777a65 |
| [mapGraphQLResponseAndLogReadError](#83a71a885a990b3a) | arg0: androidx.lifecycle.LiveData |  |
| [onInit](#cb78d3f9432eff88) | arg0: com.linkedin.android.careers.shared.argument.AbstractArgument |  |
| [onClick](#3f84e1b28b0992da) | arg0: android.view.View |  |
| [onBind](#8d7562ba1f7249c8) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onViewCreated](#f9d29df719b3235a) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onPropertyChanged](#9ed5e7a6b392b1f5) | arg0: androidx.databinding.BaseObservable, arg1: int | SKILL_ASSESSMENT_ATTEMPT_REPORTS |
| [getMultiplexedRequest](#fd799b3669ec0e96) |  | MUX |
| [getBottomSheetItemList](#bb81b8d9f056b33e) | arg0: java.util.List |  |

<a id="e7703fda7cebd350"></a>

## getDataManagerRequest

DEX: `classes.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/assessments/AssessmentsDataResourceFactory$$ExternalSyntheticLambda0;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="28893c5390ed1266"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/AssessmentsRoutes;-><clinit>()V
```

Central routes: `ASSESSMENTS_BY_CATEGORY`, `PROFILE`, `RECOMMENDED_ASSESSMENTS`.

<a id="e965a0cfd918cbc0"></a>

## neptuneJobsPreferencesApplicationPreferences

DEX: `classes6.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/assessments/AssessmentsUrlMappingImpl;->neptuneJobsPreferencesApplicationPreferences()Landroid/content/Intent;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/jobs/application-settings?hideTitle=true`.

<a id="d782be473483755c"></a>

## neptuneSkillAssessmentsIntro

DEX: `classes6.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/assessments/AssessmentsUrlMappingImpl;->neptuneSkillAssessmentsIntro()Landroid/content/Intent;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1690529`.

<a id="5064a94ee4ee3741"></a>

## onChanged

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/screeningquestion/PostApplyScreeningQuestionsFeature$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/assessments/screeningquestion/PostApplyScreeningQuestionsFeature;`. See the model inventory for field types.

<a id="ad3764e2b39a6b7e"></a>

## <init>

DEX: `classes2.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/screeningquestion/PostApplyScreeningQuestionsFeature;-><init>(Lcom/linkedin/android/forms/FormsSavedState;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/assessments/screeningquestion/PostApplyScreeningQuestionsRepository;Lcom/linkedin/android/careers/joblist/JobListRepository;Lcom/linkedin/android/careers/shared/requestconfig/RequestConfigProvider;Landroid/os/Bundle;Lcom/linkedin/android/assessments/screeningquestion/PostApplyScreeningQuestionsTransformer;Lcom/linkedin/android/careers/nba/NextBestActionPreScreeningQuestionsTransformer;)V
```


<a id="56b437901f676854"></a>

## getLearnMoreAndApplicationSettings

DEX: `classes6.dex`. Return: `android.text.SpannableStringBuilder`.

```text
Lcom/linkedin/android/assessments/screeningquestion/PreScreeningQuestionsPresenter;->getLearnMoreAndApplicationSettings()Landroid/text/SpannableStringBuilder;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/118661`.

<a id="d7490e8bfcb06fef"></a>

## invokeSuspend

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionCsqConfigFeature$createFlowBasedDelegate$$inlined$flatMapLatest$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionItemViewData;`. See the model inventory for field types.

<a id="255474b66f62d77e"></a>

## onCreate

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionCsqConfigFragment;->onCreate(Landroid/os/Bundle;)V
```


<a id="2e07ea3f52477ee2"></a>

## onClick

DEX: `classes2.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionCsqConfigPresenter$getCsqDescriptionSpan$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/130874`.

<a id="03ad80c879fc88ac"></a>

## onClick

DEX: `classes2.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionCsqConfigPresenter$getOffensiveContentSpan$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/legal/professional-community-policies`.

<a id="c1f1044579d18276"></a>

## submitQuestionsAndSettings

DEX: `classes2.dex`. Return: `com.linkedin.android.assessments.shared.aggregator.ResourceStatusAggregator`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionFeature;->submitQuestionsAndSettings()Lcom/linkedin/android/assessments/shared/aggregator/ResourceStatusAggregator;
```

Model declarations: `Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/assessments/CandidateRejectionTemplate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/assessments/CandidateRejectionTemplate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/assessments/CandidateRejectionTemplateType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/TalentAssessmentsSetting$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/TalentAssessmentsSetting;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="a424bb3386b1eda0"></a>

## getDataManagerRequest

DEX: `classes2.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionRepository$$ExternalSyntheticLambda2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `recommendationQuery` | `register:v2` | Unknown |
| `jobPosting` | `new:Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;` | Unknown |

Persisted queries: `voyagerJobsDashAssessmentsTalentQuestionRecommendations.8e7cccef751d6c803fc216075d26a506`, `voyagerJobsDashAssessmentsTalentQuestions.5a3146520dd81f3f8bf5a9f6d46d147c`.
Response fields: `jobsDashAssessmentsTalentQuestionRecommendationsByRecommendationQuery`, `jobsDashAssessmentsTalentQuestionsByJobPosting`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/TalentQuestion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/TalentQuestionRecommendation;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c9a0032b6f2709ee"></a>

## getDataManagerRequest

DEX: `classes2.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionRepository$$ExternalSyntheticLambda5;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `talentQuestionTemplateUrn` | `toString(m(field:Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionRepository;->careersGraphQLClient Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;,voyagerJobsDashAssessmentsTalentQuestionTemplates.6fe86a72c239c48aceab4aa2d18c3430,JobsAssessmentsTalentQuestionTemplatesByJobPos)` | Unknown |

Persisted queries: `voyagerJobsDashAssessmentsTalentAssessmentsSettings.016c7d216fa822bd2ea815fe9596aef0`, `voyagerJobsDashAssessmentsTalentQuestionRecommendations.1b5b9d0a5ceda67bcd04496a7420ed93`, `voyagerJobsDashAssessmentsTalentQuestionTemplates.6fe86a72c239c48aceab4aa2d18c3430`, `voyagerJobsDashAssessmentsTalentQuestionTemplates.c3d55d866cec6bd9eb7420ae83777a65`.
Response fields: `jobsDashAssessmentsTalentAssessmentsSettingsByJobPosting`, `jobsDashAssessmentsTalentQuestionRecommendationsByJobPosting`, `jobsDashAssessmentsTalentQuestionTemplatesById`, `jobsDashAssessmentsTalentQuestionTemplatesByJobPosting`.
Model declarations: `Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionRepository$$ExternalSyntheticLambda5;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/TalentAssessmentsSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/TalentQuestionRecommendation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/TalentQuestionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="83a71a885a990b3a"></a>

## mapGraphQLResponseAndLogReadError

DEX: `classes2.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionRepository;->mapGraphQLResponseAndLogReadError(Landroidx/lifecycle/LiveData;)Landroidx/lifecycle/LiveData;
```


<a id="cb78d3f9432eff88"></a>

## onInit

DEX: `classes2.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionViewModel;->onInit(Lcom/linkedin/android/careers/shared/argument/AbstractArgument;)V
```

Model declarations: `Lcom/linkedin/android/assessments/screeningquestion/ScreeningQuestionViewModel$Argument;`. See the model inventory for field types.

<a id="3f84e1b28b0992da"></a>

## onClick

DEX: `classes2.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/skillassessment/SkillAssessmentEducationAccessibilityBottomSheetFragment$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/94427`.

<a id="8d7562ba1f7249c8"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/skillassessment/SkillAssessmentHubPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SkillAssessmentCardsMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/94427`, `https://www.linkedin.com/help/linkedin/answer/a1690529`.

<a id="f9d29df719b3235a"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/skillassessment/SkillAssessmentResultsScoreInfoBottomSheetFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/94427`.

<a id="9ed5e7a6b392b1f5"></a>

## onPropertyChanged

DEX: `classes2.dex`. Return: `void`.

```text
Lcom/linkedin/android/assessments/skillassessmentdash/SkillAssessmentAttemptReportPresenter$5;->onPropertyChanged(Landroidx/databinding/BaseObservable;I)V
```

Central routes: `SKILL_ASSESSMENT_ATTEMPT_REPORTS`.
Model declarations: `Lcom/linkedin/android/assessments/skillassessmentdash/SkillAssessmentAttemptReportViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/assessments/SkillAssessmentAttemptReport$Builder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="fd799b3669ec0e96"></a>

## getMultiplexedRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/assessments/skillassessmentdash/SkillAssessmentAttemptReportRepository$1;->getMultiplexedRequest()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```

Central routes: `MUX`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/assessments/SkillAssessmentAttemptReport;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Skill;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="bb81b8d9f056b33e"></a>

## getBottomSheetItemList

DEX: `classes2.dex`. Return: `java.util.ArrayList`.

```text
Lcom/linkedin/android/assessments/videoassessment/bottomsheet/VideoAssessmentEducationBottomSheetFragment;->getBottomSheetItemList(Ljava/util/List;)Ljava/util/ArrayList;
```

Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/AAYQBAShAAgAAQAAAAAAACST5icPo_WTRfmJ4XjHkMpr8w.jpg`.
