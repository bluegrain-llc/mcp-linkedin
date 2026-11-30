# lixclient: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onClick](#a50c15bb7d2d22d3) | arg0: android.view.View |  |
| [onMenuItemClick](#3a83f411fd717690) | arg0: android.view.MenuItem |  |
| [<init>](#25f71769c5b4f3ec) | arg0: android.content.Context, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.litrackinglib.metric.Tracker, arg4: io.perfmark.Tag |  |
| [buildPostRequest](#04ed21d2ef12d53e) | arg0: com.android.billingclient.api.zzcl, arg1: androidx.room.SharedSQLiteStatement |  |
| [requestLixTreatments](#00f11a39e61198a9) | arg0: com.android.billingclient.api.zzcl, arg1: androidx.room.SharedSQLiteStatement |  |
| [onViewCreated](#df2f40b0d0c592fb) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onClick](#26e4d37e2e209be1) | arg0: android.view.View |  |
| [<init>](#4c5d5fcadb381f67) | arg0: android.content.Context, arg1: java.util.concurrent.ScheduledExecutorService, arg2: com.linkedin.android.networking.NetworkClient, arg3: com.linkedin.android.networking.interfaces.RequestFactory, arg4: com.linkedin.android.litrackinglib.metric.Tracker |  |

<a id="a50c15bb7d2d22d3"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/lixclient/LixListAdapter$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/forms/FormMultiSelectTypeaheadEntityElementViewData;`, `Lcom/linkedin/android/forms/FormSelectableOptionViewData;`, `Lcom/linkedin/android/forms/FormTypeaheadSuggestionViewModelViewData;`, `Lcom/linkedin/android/messaging/attachment/MessagingImageAttachmentViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/ActionableSuggestedEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TextSelectableOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TypeaheadCta;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TypeaheadFormSuggestionUseCase;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TypeaheadFormSuggestionViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/TypeaheadMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Insight;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/TrustInsightViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumButton;`, `Lcom/linkedin/android/pegasus/merged/gen/common/IntegerRange;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://test`.

<a id="3a83f411fd717690"></a>

## onMenuItemClick

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/lixclient/LixListFragment$$ExternalSyntheticLambda7;->onMenuItemClick(Landroid/view/MenuItem;)Z
```


<a id="25f71769c5b4f3ec"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/lixclient/LixNetworkManager;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lio/perfmark/Tag;)V
```


<a id="04ed21d2ef12d53e"></a>

## buildPostRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/lixclient/LixNetworkManager;->buildPostRequest(Lcom/android/billingclient/api/zzcl;Landroidx/room/SharedSQLiteStatement;)Lcom/linkedin/android/networking/request/AbstractRequest;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/lix/frontend/ExplicitUrnBasedLiX$Builder;`, `Lcom/linkedin/android/pegasus/gen/lix/frontend/LixBatchGetContext$Builder;`, `Lcom/linkedin/android/pegasus/gen/lix/frontend/LixTargetIdentityContext;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/lix/lixFrontendTreatmentsV2?action=batchGet`.

<a id="00f11a39e61198a9"></a>

## requestLixTreatments

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/lixclient/LixNetworkManager;->requestLixTreatments(Lcom/android/billingclient/api/zzcl;Landroidx/room/SharedSQLiteStatement;)V
```

Path/URL literals (presence does not prove endpoint use): `/lix/lixFrontendTreatmentsV2?action=batchGet`.

<a id="df2f40b0d0c592fb"></a>

## onViewCreated

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/lixclient/LixOverrideDialogFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="26e4d37e2e209be1"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/lixclient/LixOverrideShareDialogFragment$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```


<a id="4c5d5fcadb381f67"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/lixclient/PagesLixManagerImpl;-><init>(Landroid/content/Context;Ljava/util/concurrent/ScheduledExecutorService;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/litrackinglib/metric/Tracker;)V
```
