# trust: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<clinit>](#2ff5f43937a25957) |  | voyagerTrustDashContentReportingForm.81c2d0758203ee565e1b1c776c39ccb3, voyagerTrustDashContentReportingForm.8be2393b9814098acb70d8111fa219ff, voyagerTrustDashInterventionPage.3b0c7c6813e06079c8d5952acb469bf6, voyagerTrustDashInterventionPage.8fc775d4296d6fdee6237c914ac56bb3, voyagerTrustDashPolicyEducation.933c22ec49003e37a7c5667f18821235 |
| [<init>](#6fe34aab760c63e7) |  |  |
| [<init>](#7b3db2a3a926287a) | arg0: android.os.Bundle, arg1: com.linkedin.android.trust.intervention.InterventionPageTransformer, arg2: com.linkedin.android.trust.intervention.InterventionRepository, arg3: com.linkedin.android.trust.intervention.InterventionToolbarTransformer, arg4: com.linkedin.android.trust.intervention.InterventionTrackingTransformer, arg5: com.linkedin.android.infra.CachedModelStore, arg6: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg7: com.linkedin.android.litrackinglib.metric.Tracker, arg8: java.lang.String |  |
| [onEvent](#e2c3512b08b5d690) | arg0: java.lang.Object |  |
| [onEvent](#dc793e6ff78e202c) | arg0: java.lang.Object |  |
| [onRefresh](#d1b2bfa8b6449ea0) |  |  |
| [<clinit>](#f53efae6544407c4) |  |  |
| [getDataBinder](#c5ff4b7b54120d81) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="2ff5f43937a25957"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/trust/graphql/TrustGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerTrustDashContentReportingForm.81c2d0758203ee565e1b1c776c39ccb3`, `voyagerTrustDashContentReportingForm.8be2393b9814098acb70d8111fa219ff`, `voyagerTrustDashInterventionPage.3b0c7c6813e06079c8d5952acb469bf6`, `voyagerTrustDashInterventionPage.8fc775d4296d6fdee6237c914ac56bb3`, `voyagerTrustDashPolicyEducation.933c22ec49003e37a7c5667f18821235`.

<a id="6fe34aab760c63e7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/trust/graphql/TrustGraphQLClient;-><init>()V
```


<a id="7b3db2a3a926287a"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/trust/intervention/InterventionFeature;-><init>(Landroid/os/Bundle;Lcom/linkedin/android/trust/intervention/InterventionPageTransformer;Lcom/linkedin/android/trust/intervention/InterventionRepository;Lcom/linkedin/android/trust/intervention/InterventionToolbarTransformer;Lcom/linkedin/android/trust/intervention/InterventionTrackingTransformer;Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/litrackinglib/metric/Tracker;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/interventions/TrustInterventionPage;`. See the model inventory for field types.

<a id="e2c3512b08b5d690"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/trust/reporting/ReportingStepFragment$setupActionObservers$2;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/trust/reporting/StepFeature;`. See the model inventory for field types.

<a id="dc793e6ff78e202c"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/trust/reporting/ReportingStepFragment$setupActionObservers$8;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/trust/reporting/StepFeature;`. See the model inventory for field types.

<a id="d1b2bfa8b6449ea0"></a>

## onRefresh

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/trust/reporting/StepFeature$stepResourceLiveData$1;->onRefresh()Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/trust/reporting/StepFeature;`. See the model inventory for field types.

<a id="f53efae6544407c4"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/trust/reporting/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="c5ff4b7b54120d81"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/trust/reporting/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
