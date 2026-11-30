# semaphore: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#1157c4d77955d877) | arg0: android.os.Parcel |  |
| [writeToParcel](#94882544a8bc64b2) | arg0: android.os.Parcel, arg1: int |  |
| [sendActionRequest](#3abb6b9c5a2566bb) | arg0: com.linkedin.semaphore.models.android.Action, arg1: boolean |  |
| [handleOption](#ca5ad28c508d64ab) | arg0: com.linkedin.semaphore.models.android.Option |  |
| [parseSuccessResponse](#84884a2156189ee9) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [sendActionRequest](#31eb247491eb21d1) | arg0: com.linkedin.semaphore.models.android.Action, arg1: boolean |  |
| [onClick](#37551332d8b98534) | arg0: android.view.View |  |
| [sendRequest](#e326f44289eaef5e) | arg0: int, arg1: java.lang.String, arg2: android.content.Context, arg3: com.linkedin.android.networking.interfaces.ResponseListener, arg4: androidx.collection.ArrayMap, arg5: java.util.Map |  |
| [parcelRecord](#8a75a24beb8c3872) | arg0: com.linkedin.data.lite.RecordTemplate, arg1: android.os.Parcel |  |
| [parseRecord](#484a675fd095688c) | arg0: java.io.InputStream, arg1: com.linkedin.data.lite.DataTemplateBuilder |  |
| [unparcelRecord](#39c1a4fc4217a985) | arg0: android.os.Parcel, arg1: com.linkedin.data.lite.DataTemplateBuilder |  |

<a id="1157c4d77955d877"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/semaphore/dataprovider/ActionCompleteDialogArgs;-><init>(Landroid/os/Parcel;)V
```


<a id="94882544a8bc64b2"></a>

## writeToParcel

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/semaphore/dataprovider/ActionCompleteDialogArgs;->writeToParcel(Landroid/os/Parcel;I)V
```


<a id="3abb6b9c5a2566bb"></a>

## sendActionRequest

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/semaphore/dialogs/BaseReportEntityDialog;->sendActionRequest(Lcom/linkedin/semaphore/models/android/Action;Z)V
```


<a id="ca5ad28c508d64ab"></a>

## handleOption

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/semaphore/dialogs/ReportLandingFragment;->handleOption(Lcom/linkedin/semaphore/models/android/Option;)V
```

Path/URL literals (presence does not prove endpoint use): `/psettings/flagging-menu`, `/trust/block-confirmation-screen-info-v2`.

<a id="84884a2156189ee9"></a>

## parseSuccessResponse

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/semaphore/listeners/MenuFetchListener;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="31eb247491eb21d1"></a>

## sendActionRequest

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/semaphore/pages/BaseReportFragment;->sendActionRequest(Lcom/linkedin/semaphore/models/android/Action;Z)V
```


<a id="37551332d8b98534"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/semaphore/pages/PostReportPage$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PromptResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityActionBannerFeedback;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchItemUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TopicalQuestionCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetVisibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/publishing/reader/sponsor/NativeArticleGatedBannerViewData;`, `Lcom/linkedin/android/trust/reporting/ButtonActionComponentViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/csp/sct`.

<a id="e326f44289eaef5e"></a>

## sendRequest

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/semaphore/util/NetworkManagerUtil;->sendRequest(ILjava/lang/String;Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/ResponseListener;Landroidx/collection/ArrayMap;Ljava/util/Map;)V
```


<a id="8a75a24beb8c3872"></a>

## parcelRecord

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/semaphore/util/Utils;->parcelRecord(Lcom/linkedin/data/lite/RecordTemplate;Landroid/os/Parcel;)V
```


<a id="484a675fd095688c"></a>

## parseRecord

DEX: `classes6.dex`. Return: `com.linkedin.data.lite.RecordTemplate`.

```text
Lcom/linkedin/android/semaphore/util/Utils;->parseRecord(Ljava/io/InputStream;Lcom/linkedin/data/lite/DataTemplateBuilder;)Lcom/linkedin/data/lite/RecordTemplate;
```


<a id="39c1a4fc4217a985"></a>

## unparcelRecord

DEX: `classes6.dex`. Return: `com.linkedin.data.lite.RecordTemplate`.

```text
Lcom/linkedin/android/semaphore/util/Utils;->unparcelRecord(Landroid/os/Parcel;Lcom/linkedin/data/lite/DataTemplateBuilder;)Lcom/linkedin/data/lite/RecordTemplate;
```
