# dev: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onCreate](#04913dceae2a6887) | arg0: android.os.Bundle |  |
| [getDataManagerRequest](#8f5bbce03963d2cc) |  | DASH_JOB_APPLICATIONS, voyagerHiringDashJobApplicantsManagementSettings.1b5464cc793e49b8f5071b8cdb0a58f4, voyagerHiringDashJobApplications.d5213a1a170574850b8a7a3d6c1123e2 |
| [modify](#af82ece9885e5dee) | arg0: java.lang.Object |  |
| [onReactionCountChanged](#c6ce88ef955eb66b) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.ReactionType, arg1: long |  |
| [onRealTimeResourceReceived](#76c49335f1be0225) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [run](#dff98bd8995601a1) |  |  |
| [<init>](#d2c23b0f4edf5e72) |  |  |
| [createOverlayView$dev_settings](#f0299c5f4a749998) |  |  |
| [<init>](#9336271510b8835b) | arg0: com.linkedin.android.dev.settings.OverlayService, arg1: android.view.WindowManager, arg2: int, arg3: com.linkedin.android.dev.settings.OverlayService, arg4: com.linkedin.android.dev.settings.OverlayService, arg5: com.linkedin.android.dev.settings.OverlayService, arg6: kotlin.jvm.functions.Function0 |  |
| [FilterChipComponent](#bf194cfaf188ac79) | arg0: com.linkedin.android.dev.settings.overlay.trackingoverlay.ui.components.FilterChip, arg1: androidx.compose.ui.Modifier, arg2: androidx.compose.runtime.Composer, arg3: int, arg4: int |  |
| [EventListScreen](#772eba770c23bd9d) | arg0: kotlin.jvm.functions.Function1, arg1: kotlin.jvm.functions.Function0, arg2: kotlin.jvm.functions.Function0, arg3: com.linkedin.android.dev.settings.overlay.trackingoverlay.viewmodel.EventListViewModel, arg4: androidx.compose.runtime.Composer, arg5: int |  |
| [FiltersScreen](#29a1678823cee9c4) | arg0: com.linkedin.android.dev.settings.overlay.trackingoverlay.viewmodel.FiltersViewModel$FilterType, arg1: kotlin.jvm.functions.Function0, arg2: com.linkedin.android.dev.settings.overlay.trackingoverlay.viewmodel.FiltersViewModel, arg3: androidx.compose.runtime.Composer, arg4: int |  |
| [<init>](#4b37c29ded2d8675) | arg0: com.linkedin.android.dev.settings.overlay.trackingoverlay.data.repository.EventRepository, arg1: com.linkedin.android.dev.settings.overlay.trackingoverlay.data.preferences.FilterPreferences, arg2: com.linkedin.android.dev.settings.overlay.trackingoverlay.viewmodel.FiltersViewModel$FilterType |  |

<a id="04913dceae2a6887"></a>

## onCreate

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/DiscoverDevSettingsFragment;->onCreate(Landroid/os/Bundle;)V
```


<a id="8f5bbce03963d2cc"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/dev/settings/OverlayMessagesView$$ExternalSyntheticLambda0;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `jobApplicantsManagementSettingsUrn` | `register:v1` | Unknown |
| `jobApplicationUrn` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplicantsManagementSettings;->BUILDER Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplicantsManagementSettingsBuilder;` | Unknown |

Central routes: `DASH_JOB_APPLICATIONS`.
Persisted queries: `voyagerHiringDashJobApplicantsManagementSettings.1b5464cc793e49b8f5071b8cdb0a58f4`, `voyagerHiringDashJobApplications.d5213a1a170574850b8a7a3d6c1123e2`.
Response fields: `hiringDashJobApplicantsManagementSettingsById`, `hiringDashJobApplicationsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplicantsManagementSettings;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobApplication;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="af82ece9885e5dee"></a>

## modify

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/OverlayMessagesView$$ExternalSyntheticLambda0;->modify(Ljava/lang/Object;)V
```


<a id="c6ce88ef955eb66b"></a>

## onReactionCountChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/OverlayMessagesView$$ExternalSyntheticLambda0;->onReactionCountChanged(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;J)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionTypeCount$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionTypeCount;`. See the model inventory for field types.

<a id="76c49335f1be0225"></a>

## onRealTimeResourceReceived

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/OverlayMessagesView$$ExternalSyntheticLambda0;->onRealTimeResourceReceived(Lcom/linkedin/android/architecture/data/Resource;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="dff98bd8995601a1"></a>

## run

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/OverlayService$$ExternalSyntheticLambda0;->run()V
```


<a id="d2c23b0f4edf5e72"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/OverlayService;-><init>()V
```


<a id="f0299c5f4a749998"></a>

## createOverlayView$dev_settings

DEX: `classes3.dex`. Return: `android.view.View`.

```text
Lcom/linkedin/android/dev/settings/overlay/renderers/BasicTextOverlayRenderer;->createOverlayView$dev_settings()Landroid/view/View;
```


<a id="9336271510b8835b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/TrackingOverlayRenderer;-><init>(Lcom/linkedin/android/dev/settings/OverlayService;Landroid/view/WindowManager;ILcom/linkedin/android/dev/settings/OverlayService;Lcom/linkedin/android/dev/settings/OverlayService;Lcom/linkedin/android/dev/settings/OverlayService;Lkotlin/jvm/functions/Function0;)V
```


<a id="bf194cfaf188ac79"></a>

## FilterChipComponent

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/ui/components/FilterSummaryKt;->FilterChipComponent(Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/ui/components/FilterChip;Landroidx/compose/ui/Modifier;Landroidx/compose/runtime/Composer;II)V
```


<a id="772eba770c23bd9d"></a>

## EventListScreen

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/ui/screens/EventListScreenKt;->EventListScreen(Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function0;Lkotlin/jvm/functions/Function0;Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/viewmodel/EventListViewModel;Landroidx/compose/runtime/Composer;I)V
```


<a id="29a1678823cee9c4"></a>

## FiltersScreen

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/ui/screens/FiltersScreenKt;->FiltersScreen(Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/viewmodel/FiltersViewModel$FilterType;Lkotlin/jvm/functions/Function0;Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/viewmodel/FiltersViewModel;Landroidx/compose/runtime/Composer;I)V
```


<a id="4b37c29ded2d8675"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/viewmodel/FiltersViewModel;-><init>(Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/data/repository/EventRepository;Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/data/preferences/FilterPreferences;Lcom/linkedin/android/dev/settings/overlay/trackingoverlay/viewmodel/FiltersViewModel$FilterType;)V
```
