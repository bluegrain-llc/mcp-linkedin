# ads: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [neptuneAdsAddPayment](#3ff8c737ba6401c0) | arg0: java.lang.String |  |
| [neptuneAdsBoost](#6454c6c7ef32cf85) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String |  |
| [handlePixliRequest](#4600e7b04f197fde) | arg0: android.webkit.WebView, arg1: android.webkit.WebResourceRequest |  |
| [findConversions](#5ef80cec0b86d692) | arg0: long, arg1: java.lang.String, arg2: java.lang.Long, arg3: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerFeedDashAdConversion.adf91480681b00c365fee835f13a2061 |
| [findConversionsByWebsiteActionRequestIds](#82d121700d5fcd83) | arg0: java.util.List, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [invoke](#d2cfee6233558320) | arg0: java.lang.Object |  |
| [findConversionUseCase](#ded8501e34df6628) | arg0: int | voyagerFeedDashConversionUseCase.3d9219a955a32f1acec84f75eb56afa7 |
| [invoke](#c2842461f367aff7) | arg0: java.lang.Object |  |
| [trackODAConversions](#398c6f3afdd72602) | arg0: java.util.ArrayList, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerAdstrackingDashODAConversions.ac49b5105175043e1e61f9781b81a5f3 |
| [trackODAEngagements](#6de0cd491d531c84) | arg0: java.util.ArrayList, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerAdstrackingDashODAEngagements.0e2958d0af1089bf46bc9b335c8bcbe1 |
| [trackODAOptimizationConversions](#afcc69de3f9a1312) | arg0: java.util.ArrayList, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerAdstrackingDashODAConversions.75276bcc92286a8c61a7f6afe88e2bc6 |
| [trackODAUnattributedConversions](#9504945812a12032) | arg0: java.util.List, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerAdstrackingDashODAUnattributedConversions.502576d544c4a78c73f1b13f6685ff9b |
| [fetchWebsiteActionConversions](#a13e5260e0fc2e40) | arg0: java.util.ArrayList, arg1: java.util.List, arg2: com.linkedin.android.ads.attribution.api.repo.AdsConversionRepository, arg3: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [handleNonFatalErrors](#25d67999c17cef92) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.Throwable |  |
| [onCreate](#83bf8c3bd2bb8869) | arg0: android.os.Bundle |  |
| [onReceivedError](#43e4dfa68ac978de) | arg0: int, arg1: java.lang.String |  |
| [shouldInterceptRequest](#45b1eedd1c244767) | arg0: android.webkit.WebView, arg1: android.webkit.WebResourceRequest |  |
| [shouldOverrideUrlLoading](#b79b35f98d876025) | arg0: android.webkit.WebView, arg1: java.lang.String |  |
| [onCreate](#28ad0ec0e86cb7c0) | arg0: android.os.Bundle |  |
| [onWebClientNavigationFinished](#36bdfc466f16a02a) |  |  |
| [shouldOverrideUrlLoading](#107d738a1887f2f0) | arg0: java.lang.String, arg1: boolean |  |
| [trackWebPageLoaded](#c57576ed04430282) | arg0: android.net.Uri, arg1: android.webkit.WebResourceResponse, arg2: java.lang.String |  |
| [onClick](#c0840eaaef8b4c72) | arg0: android.view.View |  |
| [<clinit>](#52610e3cac104113) |  | voyagerAdstrackingDashODAConversions.75276bcc92286a8c61a7f6afe88e2bc6, voyagerAdstrackingDashODAConversions.ac49b5105175043e1e61f9781b81a5f3, voyagerAdstrackingDashODAEngagements.0e2958d0af1089bf46bc9b335c8bcbe1, voyagerAdstrackingDashODAUnattributedConversions.502576d544c4a78c73f1b13f6685ff9b, voyagerFeedDashAdConversion.1310130d23bb1ecc2437a2b7226fb432, voyagerFeedDashAdConversion.adf91480681b00c365fee835f13a2061, voyagerFeedDashCampaignConversion.e8b522022e9c93ca412f117cb025b53b, voyagerFeedDashConversionUseCase.3d9219a955a32f1acec84f75eb56afa7, voyagerIdentityDashPrivacySettings.cc0f4506d384c3e340c7de62e2c8ab48 |
| [<init>](#711456bc9d936242) |  |  |
| [invokeSuspend](#c1f97489a6133fea) | arg0: java.lang.Object |  |
| [<clinit>](#d9f9e6bf6a9939f9) |  |  |
| [getDataBinder](#9b868312de5ad92b) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#c5b542b1c0ddd75d) |  |  |
| [getDataBinder](#a3d592fd3d285f09) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#4fed01fa58fc6236) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |

<a id="3ff8c737ba6401c0"></a>

## neptuneAdsAddPayment

DEX: `classes6.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/ads/AdsUrlMappingImpl;->neptuneAdsAddPayment(Ljava/lang/String;)Landroid/content/Intent;
```

Path/URL literals (presence does not prove endpoint use): `https://www\.linkedin\.com/notifications/ads\?status=cancel.*`, `https://www\.linkedin\.com/notifications/ads\?status=success.*`.

<a id="6454c6c7ef32cf85"></a>

## neptuneAdsBoost

DEX: `classes6.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/ads/AdsUrlMappingImpl;->neptuneAdsBoost(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Landroid/content/Intent;
```

Path/URL literals (presence does not prove endpoint use): `https://mobile-bridge\.linkedin\.com/boost/success.*`.

<a id="4600e7b04f197fde"></a>

## handlePixliRequest

DEX: `classes.dex`. Return: `android.webkit.WebResourceResponse`.

```text
Lcom/linkedin/android/ads/attribution/PixliRequestHelperImpl;->handlePixliRequest(Landroid/webkit/WebView;Landroid/webkit/WebResourceRequest;)Landroid/webkit/WebResourceResponse;
```


<a id="5ef80cec0b86d692"></a>

## findConversions

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsConversionRepositoryImpl;->findConversions(JLjava/lang/String;Ljava/lang/Long;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conversionId` | `register:v10` | Unknown |
| `insightTagId` | `register:v2` | Unknown |
| `url` | `register:v9` | Unknown |

Persisted queries: `voyagerFeedDashAdConversion.adf91480681b00c365fee835f13a2061`.
Response fields: `feedDashAdConversionByFindAdConversion`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/revenue/AdConversion;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="82d121700d5fcd83"></a>

## findConversionsByWebsiteActionRequestIds

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsConversionRepositoryImpl;->findConversionsByWebsiteActionRequestIds(Ljava/util/List;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="d2cfee6233558320"></a>

## invoke

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsConversionUseCaseRepositoryImpl$findConversionUseCase$2$1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="ded8501e34df6628"></a>

## findConversionUseCase

DEX: `classes.dex`. Return: `kotlinx.coroutines.flow.Flow`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsConversionUseCaseRepositoryImpl;->findConversionUseCase(I)Lkotlinx/coroutines/flow/Flow;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `insightTagId` | `new:Ljava/lang/Long;` | Unknown |

Persisted queries: `voyagerFeedDashConversionUseCase.3d9219a955a32f1acec84f75eb56afa7`.
Response fields: `feedDashConversionUseCaseByFindConversionUseCase`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/revenue/conversions/ConversionUseCase;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c2842461f367aff7"></a>

## invoke

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsPrivacySettingsRepositoryImpl$getPrivacySettings$1$1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="398c6f3afdd72602"></a>

## trackODAConversions

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsTrackingODARepositoryImpl;->trackODAConversions(Ljava/util/ArrayList;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conversions` | `register:v8` | Unknown |

Persisted queries: `voyagerAdstrackingDashODAConversions.ac49b5105175043e1e61f9781b81a5f3`.
Response fields: `doTrackConversionsAdstrackingDashODAConversions`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="6de0cd491d531c84"></a>

## trackODAEngagements

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsTrackingODARepositoryImpl;->trackODAEngagements(Ljava/util/ArrayList;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `engagements` | `register:v8` | Unknown |

Persisted queries: `voyagerAdstrackingDashODAEngagements.0e2958d0af1089bf46bc9b335c8bcbe1`.
Response fields: `doTrackEngagementsAdstrackingDashODAEngagements`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="afcc69de3f9a1312"></a>

## trackODAOptimizationConversions

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsTrackingODARepositoryImpl;->trackODAOptimizationConversions(Ljava/util/ArrayList;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conversions` | `register:v8` | Unknown |

Persisted queries: `voyagerAdstrackingDashODAConversions.75276bcc92286a8c61a7f6afe88e2bc6`.
Response fields: `doTrackOptimizationConversionsAdstrackingDashODAConversions`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="9504945812a12032"></a>

## trackODAUnattributedConversions

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/repo/AdsTrackingODARepositoryImpl;->trackODAUnattributedConversions(Ljava/util/List;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `unattributedConversions` | `register:v8` | Unknown |

Persisted queries: `voyagerAdstrackingDashODAUnattributedConversions.502576d544c4a78c73f1b13f6685ff9b`.
Response fields: `doTrackUnattributedConversionsAdstrackingDashODAUnattributedConversions`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="a13e5260e0fc2e40"></a>

## fetchWebsiteActionConversions

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/attribution/impl/service/ConversionServiceImpl;->fetchWebsiteActionConversions(Ljava/util/ArrayList;Ljava/util/List;Lcom/linkedin/android/ads/attribution/api/repo/AdsConversionRepository;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="25d67999c17cef92"></a>

## handleNonFatalErrors

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/attribution/impl/util/AdsCrashReporterUtil;->handleNonFatalErrors(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Throwable;)V
```


<a id="83bf8c3bd2bb8869"></a>

## onCreate

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/attribution/videocpc/AdsSponsoredVideoWebViewerFragment;->onCreate(Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="43e4dfa68ac978de"></a>

## onReceivedError

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/attribution/videocpc/AdsSponsoredVideoWebViewerFragment;->onReceivedError(ILjava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="45b1eedd1c244767"></a>

## shouldInterceptRequest

DEX: `classes.dex`. Return: `android.webkit.WebResourceResponse`.

```text
Lcom/linkedin/android/ads/attribution/videocpc/AdsSponsoredVideoWebViewerFragment;->shouldInterceptRequest(Landroid/webkit/WebView;Landroid/webkit/WebResourceRequest;)Landroid/webkit/WebResourceResponse;
```


<a id="b79b35f98d876025"></a>

## shouldOverrideUrlLoading

DEX: `classes.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/ads/attribution/videocpc/AdsSponsoredVideoWebViewerFragment;->shouldOverrideUrlLoading(Landroid/webkit/WebView;Ljava/lang/String;)Z
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="28ad0ec0e86cb7c0"></a>

## onCreate

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/attribution/webview/AdsSponsoredWebViewerFragment;->onCreate(Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="36bdfc466f16a02a"></a>

## onWebClientNavigationFinished

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/attribution/webview/AdsSponsoredWebViewerFragment;->onWebClientNavigationFinished()V
```

Path/URL literals (presence does not prove endpoint use): `https://`.

<a id="107d738a1887f2f0"></a>

## shouldOverrideUrlLoading

DEX: `classes.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/ads/attribution/webview/AdsSponsoredWebViewerFragment;->shouldOverrideUrlLoading(Ljava/lang/String;Z)Z
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="c57576ed04430282"></a>

## trackWebPageLoaded

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/attribution/webview/SponsoredWebTracker;->trackWebPageLoaded(Landroid/net/Uri;Landroid/webkit/WebResourceResponse;Ljava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="c0840eaaef8b4c72"></a>

## onClick

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/dev/attribution/phaseone/tabs/ControlMenuFragment$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://px4.ads.linkedin.com/collect?v=2&fmt=js&pid=6916&time=1677711350217&url=https%3A%2F%2Fbusiness.linkedin.com%2Ftalent-solutions&e_ipv6=AQLQUgSYqnTViAAAAYafY5oKRDrRYpLAHItnhcy_YDTGcyGwykPCDRdRZY01cGpwt9EZXYBhPw`.

<a id="52610e3cac104113"></a>

## <clinit>

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/graphql/AdsGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerAdstrackingDashODAConversions.75276bcc92286a8c61a7f6afe88e2bc6`, `voyagerAdstrackingDashODAConversions.ac49b5105175043e1e61f9781b81a5f3`, `voyagerAdstrackingDashODAEngagements.0e2958d0af1089bf46bc9b335c8bcbe1`, `voyagerAdstrackingDashODAUnattributedConversions.502576d544c4a78c73f1b13f6685ff9b`, `voyagerFeedDashAdConversion.1310130d23bb1ecc2437a2b7226fb432`, `voyagerFeedDashAdConversion.adf91480681b00c365fee835f13a2061`, `voyagerFeedDashCampaignConversion.e8b522022e9c93ca412f117cb025b53b`, `voyagerFeedDashConversionUseCase.3d9219a955a32f1acec84f75eb56afa7`, `voyagerIdentityDashPrivacySettings.cc0f4506d384c3e340c7de62e2c8ab48`.

<a id="711456bc9d936242"></a>

## <init>

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/graphql/AdsGraphQLClient;-><init>()V
```


<a id="c1f97489a6133fea"></a>

## invokeSuspend

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/ads/testapp/AdsTestAppViewModel$deleteAllRecords$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Path/URL literals (presence does not prove endpoint use): `https://px.jobs.linkedin.com/collect?pid=1`.

<a id="d9f9e6bf6a9939f9"></a>

## <clinit>

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="9b868312de5ad92b"></a>

## getDataBinder

DEX: `classes.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/ads/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="c5b542b1c0ddd75d"></a>

## <clinit>

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/ads/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="a3d592fd3d285f09"></a>

## getDataBinder

DEX: `classes.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/ads/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="4fed01fa58fc6236"></a>

## getDataBinder

DEX: `classes.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/ads/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
