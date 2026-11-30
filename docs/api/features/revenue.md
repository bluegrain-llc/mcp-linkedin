# revenue: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [neptuneLandingpageCanvas](#388d8af277287eb3) | arg0: java.lang.String, arg1: java.lang.String |  |
| [<init>](#d1515d2964d50590) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#ad7047b36069bf82) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String |  |
| [getDataManagerRequest](#b81b8848ff68924d) |  |  |
| [<clinit>](#e39fa538dd343a75) |  | voyagerFeedDashLeadGenForm.108af2194f606193af3ef35cb028a793, voyagerFeedDashLeadGenForm.60874715a417eff6eba0444115efd785 |
| [<init>](#3001ca48b47d888a) |  |  |
| [leadGenFormById](#51f8922295d22c51) | arg0: java.lang.String | voyagerFeedDashLeadGenForm.60874715a417eff6eba0444115efd785 |
| [apply](#4bd9e13f2adf4c98) | arg0: com.linkedin.android.revenue.leadgenform.LeadGenBookAppointmentWebViewTransformer$TransformerInput |  |
| [submitForm](#a3b0f11c3fa425fe) | arg0: android.view.View |  |
| [<init>](#b28b4261b57dd284) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.revenue.leadgenform.LeadGenFormRepository, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.sponsoredcontent.leadgen.LeadGenForm, arg4: java.lang.String, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#71579f979aa57069) |  |  |
| [<clinit>](#4ee08d6c6eb51827) |  | FEED_DASH_LEAD_GEN_FORM |
| [fetchLeadGenForm](#f20901735513e837) | arg0: java.lang.String |  |
| [saveLeadGenFormToCache](#0c9f36ac9a60969c) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.sponsoredcontent.leadgen.LeadGenForm |  |
| [onClick](#4289bf133c02b8db) | arg0: android.view.View |  |
| [onViewCreated](#ffe91c99b678e5f0) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onClick](#4192cba8abe07763) | arg0: android.view.View |  |
| [<clinit>](#aecf029581f5459b) |  |  |
| [getDataBinder](#0c89c4c1e90305ce) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="388d8af277287eb3"></a>

## neptuneLandingpageCanvas

DEX: `classes6.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/revenue/RevenueUrlMappingImpl;->neptuneLandingpageCanvas(Ljava/lang/String;Ljava/lang/String;)Landroid/content/Intent;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="d1515d2964d50590"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/adchoice/AdChoiceRepository$fetchAdChoice$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="ad7047b36069bf82"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/adchoice/AdChoiceRepository$fetchAdChoice$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="b81b8848ff68924d"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/revenue/adchoice/AdChoiceRepository$fetchAdChoice$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/AdServing;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="e39fa538dd343a75"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/graphql/RevenueGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerFeedDashLeadGenForm.108af2194f606193af3ef35cb028a793`, `voyagerFeedDashLeadGenForm.60874715a417eff6eba0444115efd785`.

<a id="3001ca48b47d888a"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/graphql/RevenueGraphQLClient;-><init>()V
```


<a id="51f8922295d22c51"></a>

## leadGenFormById

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/revenue/graphql/RevenueGraphQLClient;->leadGenFormById(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `urn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerFeedDashLeadGenForm.60874715a417eff6eba0444115efd785`.
Response fields: `feedDashLeadGenFormById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`. See the model inventory for field types.

<a id="4bd9e13f2adf4c98"></a>

## apply

DEX: `classes6.dex`. Return: `com.linkedin.android.revenue.leadgenform.LeadGenBookAppointmentWebViewViewData`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenBookAppointmentWebViewTransformer;->apply(Lcom/linkedin/android/revenue/leadgenform/LeadGenBookAppointmentWebViewTransformer$TransformerInput;)Lcom/linkedin/android/revenue/leadgenform/LeadGenBookAppointmentWebViewViewData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Link;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/InputComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenFormQuestion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenFormSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenGatedContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/TextFieldType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/TextInputComponent;`, `Lcom/linkedin/android/revenue/leadgenform/LeadGenBookAppointmentWebViewTransformer$TransformerInput;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/mwlite/feed/book-appointment/?bookingUrl=`.

<a id="a3b0f11c3fa425fe"></a>

## submitForm

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenFormBaseFragment;->submitForm(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Link;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/DropdownSelectComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/DropdownSelectComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/InputComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/InputComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/InputComponentForWrite$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenFormQuestion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenFormQuestion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenFormSection$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenFormSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenGatedContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/MultipleChoiceQuestionOptions$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/MultipleChoiceQuestionOptions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/TextFieldComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/TextFieldComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/TextInputComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/TextInputComponent;`, `Lcom/linkedin/android/revenue/leadgenform/LeadGenAggregateResponse;`, `Lcom/linkedin/android/revenue/leadgenform/LeadGenFormBaseFragment;`, `Lcom/linkedin/android/revenue/leadgenform/LeadGenFragmentTrackingManager;`. See the model inventory for field types.

<a id="b28b4261b57dd284"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenFormRepository$getPublishLeadGenFormLiveData$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/revenue/leadgenform/LeadGenFormRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="71579f979aa57069"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenFormRepository$getPublishLeadGenFormLiveData$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/revenue/leadgenform/LeadGenFormRepository$getPublishLeadGenFormLiveData$1;`. See the model inventory for field types.

<a id="4ee08d6c6eb51827"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenFormRepository;-><clinit>()V
```

Central routes: `FEED_DASH_LEAD_GEN_FORM`.

<a id="f20901735513e837"></a>

## fetchLeadGenForm

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenFormRepository;->fetchLeadGenForm(Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="0c9f36ac9a60969c"></a>

## saveLeadGenFormToCache

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenFormRepository;->saveLeadGenFormToCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`. See the model inventory for field types.

<a id="4289bf133c02b8db"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenWorkEmailConsentBottomSheetFragment$createCtaClickListener$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.

<a id="ffe91c99b678e5f0"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/leadgenform/LeadGenWorkEmailConsentBottomSheetFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1702036`.

<a id="4192cba8abe07763"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/leadgenform/tracker/LeadGenTrackingClickBehavior;->onClick(Landroid/view/View;)V
```


<a id="aecf029581f5459b"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/revenue/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="0c89c4c1e90305ce"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/revenue/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
