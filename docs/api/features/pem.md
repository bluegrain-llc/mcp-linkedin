# pem: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [tryExtract](#3ad1d3bb3ce2513d) | arg0: java.lang.Throwable |  |
| [onResponse](#17f2283860ad4e27) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [invoke](#a1899290616c9c64) | arg0: java.lang.Object |  |
| [invoke](#2abc0bb2b2765edd) | arg0: java.lang.Object |  |
| [onResponse](#9aa9f0429212ad90) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [invoke](#462345d2dc250d97) | arg0: java.lang.Object |  |
| [onResponse](#fbc35aa0a43600e6) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [invoke](#3d40b4b2df686045) |  |  |
| [invoke](#08a86812ed2268b5) |  |  |
| [addFeatureDegradationTracking](#e3c77c6907ba16da) | arg0: com.linkedin.android.datamanager.DataRequest$Builder, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata[] |  |
| [addGraphQLFeatureDegradationTracking](#bd4738ac9554432d) | arg0: com.linkedin.android.datamanager.DataRequest$Builder, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata[] |  |
| [addPartitioningKeyHeader](#79082f6363e1c8bf) | arg0: com.linkedin.android.datamanager.DataRequest$Builder, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [generateRequestHeaders](#758af86d7aa0551e) | arg0: java.util.Set |  |
| [safeAppendHeaders](#125df9f771b4e312) | arg0: com.linkedin.android.datamanager.DataRequest$Builder, arg1: java.util.Map |  |
| [trackErrorPage](#836b3e9e39226cd9) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.Throwable, arg2: com.linkedin.android.infra.tos.ToSHttpNetwork |  |
| [trackGraphQLResponse](#62a532e9b88f2b9b) | arg0: com.linkedin.android.datamanager.DataStoreResponse, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.util.Set, arg3: java.lang.String, arg4: java.util.List, arg5: com.linkedin.android.pem.PemTrackingOptions |  |
| [trackResponse](#14236bf41657a517) | arg0: com.linkedin.android.datamanager.DataStoreResponse, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.util.Set, arg3: java.lang.String, arg4: java.util.List, arg5: java.util.List |  |
| [addPemGraphQLTrackingConfig](#60bf1eda283d2a7d) | arg0: com.linkedin.android.datamanager.GraphQLRequestConfig, arg1: com.linkedin.android.pem.PemTracker, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.pem.PemTrackingOptions, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata[] |  |
| [classifyGraphQLResponseErrorTypeAndStatusCode](#4f0b8c4cfb0064c6) | arg0: com.linkedin.android.graphqldatamanager.GraphQLResponse, arg1: java.lang.Integer, arg2: com.linkedin.gen.avro2pegasus.events.common.pem.ResponseErrorTypeV2 |  |

<a id="3ad1d3bb3ce2513d"></a>

## tryExtract

DEX: `classes6.dex`. Return: `com.android.billingclient.api.zzcr`.

```text
Lcom/linkedin/android/pem/PemNetworkRequestExceptionExtractorImpl;->tryExtract(Ljava/lang/Throwable;)Lcom/android/billingclient/api/zzcr;
```


<a id="17f2283860ad4e27"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="a1899290616c9c64"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameCompletionAttributes;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/PlayerDetailsUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PageMailboxConversationTopic;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/GPBPurchaseDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/PremiumPlanPriceDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/CustomInviteComposeView;`, `Lcom/linkedin/android/pegasus/gen/batch/BatchCreate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CreateIdEntityStatus;`, `Lcom/linkedin/android/profile/photo/view/ProfileImageViewerArgumentData;`, `Lproto/sdui/StateUpdate$Source;`, `Lproto/sdui/components/core/layout/CrossAxisAlignment;`. See the model inventory for field types.

<a id="2abc0bb2b2765edd"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda2;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;`, `Lcom/linkedin/android/pages/admin/competitor/edit/PagesCompetitorAnalyticsEditFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/EntityInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/GPBPurchaseDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/PremiumPlanPriceDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/PremiumPricingInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadQueryForInput$Builder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata$Builder;`. See the model inventory for field types.

<a id="9aa9f0429212ad90"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda4;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="462345d2dc250d97"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda5;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/EntityInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsObject;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Dropdown;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/DropdownItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/DropdownItemValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Hashtag;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationCallToActionUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProductAddSkillCallToAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProductCallToAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProductCallToActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProductLeadGenFormCallToAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organizationfeed/OrganizationFeaturedContentMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/Me;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/premium/analytics/RequestContext;`. See the model inventory for field types.

<a id="fbc35aa0a43600e6"></a>

## onResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda7;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaAssetStatus;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`. See the model inventory for field types.

<a id="3d40b4b2df686045"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda8;->invoke()Ljava/lang/Object;
```


<a id="08a86812ed2268b5"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda9;->invoke()Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/sdui/viewdata/text/TextModelViewData;`, `Lproto/sdui/components/core/form/DatePickerInputType;`. See the model inventory for field types.

<a id="e3c77c6907ba16da"></a>

## addFeatureDegradationTracking

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl;->addFeatureDegradationTracking(Lcom/linkedin/android/datamanager/DataRequest$Builder;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/util/List;[Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="bd4738ac9554432d"></a>

## addGraphQLFeatureDegradationTracking

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl;->addGraphQLFeatureDegradationTracking(Lcom/linkedin/android/datamanager/DataRequest$Builder;Lcom/linkedin/android/tracking/v2/event/PageInstance;[Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="79082f6363e1c8bf"></a>

## addPartitioningKeyHeader

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl;->addPartitioningKeyHeader(Lcom/linkedin/android/datamanager/DataRequest$Builder;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="758af86d7aa0551e"></a>

## generateRequestHeaders

DEX: `classes3.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl;->generateRequestHeaders(Ljava/util/Set;)Ljava/util/Map;
```


<a id="125df9f771b4e312"></a>

## safeAppendHeaders

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl;->safeAppendHeaders(Lcom/linkedin/android/datamanager/DataRequest$Builder;Ljava/util/Map;)V
```


<a id="836b3e9e39226cd9"></a>

## trackErrorPage

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl;->trackErrorPage(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/Throwable;Lcom/linkedin/android/infra/tos/ToSHttpNetwork;)V
```


<a id="62a532e9b88f2b9b"></a>

## trackGraphQLResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl;->trackGraphQLResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/pem/PemTrackingOptions;)V
```


<a id="14236bf41657a517"></a>

## trackResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerImpl;->trackResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Ljava/lang/String;Ljava/util/List;Ljava/util/List;)V
```


<a id="60bf1eda283d2a7d"></a>

## addPemGraphQLTrackingConfig

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/pem/PemTrackerUtil;->addPemGraphQLTrackingConfig(Lcom/linkedin/android/datamanager/GraphQLRequestConfig;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pem/PemTrackingOptions;[Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="4f0b8c4cfb0064c6"></a>

## classifyGraphQLResponseErrorTypeAndStatusCode

DEX: `classes3.dex`. Return: `kotlin.Pair`.

```text
Lcom/linkedin/android/pem/ResponseErrorUtilsKt;->classifyGraphQLResponseErrorTypeAndStatusCode(Lcom/linkedin/android/graphqldatamanager/GraphQLResponse;Ljava/lang/Integer;Lcom/linkedin/gen/avro2pegasus/events/common/pem/ResponseErrorTypeV2;)Lkotlin/Pair;
```
