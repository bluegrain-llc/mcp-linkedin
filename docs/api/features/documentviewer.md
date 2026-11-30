# documentviewer: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onEnterViewPort](#a5b5072561b5b247) | arg0: int, arg1: android.view.View |  |
| [onImageLoadEnded](#bc0d2182d5669d4e) | arg0: java.lang.String, arg1: boolean, arg2: java.util.Map, arg3: int |  |
| [fetchImageManifest](#dfbe3dc921afef9b) | arg0: java.lang.String |  |
| [fetchPrimaryManifest](#da164a62f4b52c18) | arg0: java.lang.String |  |
| [loadImageManifest](#9da826efaeab1041) | arg0: java.lang.String, arg1: com.linkedin.android.documentviewer.compose.DocumentImageLoader$loadManifestImages$1 |  |
| [loadMasterManifest](#0e5cd55456c9892e) | arg0: com.linkedin.android.documentviewer.compose.source.Source, arg1: com.linkedin.android.documentviewer.compose.DocumentImageLoader$loadManifestImages$1 |  |
| [<init>](#6c37bf555d15f5a0) | arg0: android.content.Context, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: com.linkedin.android.documentviewer.compose.DocumentPlayerConfig |  |
| [<init>](#9c481a13a3c7753e) | arg0: com.linkedin.android.litrackinglib.metric.Tracker, arg1: int, arg2: com.linkedin.android.tracking.sensor.MetricsSensor, arg3: boolean |  |
| [onDocumentVisible](#6f78509f72c019ff) | arg0: avro.com.linkedin.documentviewer.gen.avro2pegasus.events.media.DocumentType, arg1: com.linkedin.android.documentviewer.compose.source.Source |  |
| [onPageVisible](#7262fef70932bf9c) | arg0: avro.com.linkedin.documentviewer.gen.avro2pegasus.events.media.DocumentType, arg1: com.linkedin.android.documentviewer.compose.source.Source, arg2: int, arg3: int, arg4: int |  |
| [<init>](#d6864d1ccc82ae56) | arg0: android.content.Context, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.documentviewer.core.BitmapPool, arg4: com.linkedin.android.lixclient.LixListFragment$$ExternalSyntheticLambda1, arg5: com.linkedin.android.documentviewer.core.DocumentLoaderConfig, arg6: com.linkedin.android.litrackinglib.metric.Tracker |  |
| [load](#7269d270512833f1) | arg0: com.google.android.gms.auth.zzg | MEDIA_ASSET_STATUS_DASH |

<a id="a5b5072561b5b247"></a>

## onEnterViewPort

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/LiDocumentViewer$1;->onEnterViewPort(ILandroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/documentviewer/core/DocumentViewer;`, `Lcom/linkedin/android/groups/dash/entity/betanotice/GroupsBetaNoticeCardViewData;`, `Lcom/linkedin/android/groups/dash/entity/promonudge/GroupsPromoNudgeViewData;`, `Lcom/linkedin/android/groups/dash/entity/promotions/GroupsPromotionCardViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupPromotion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/DetailScreenNavigationDestination;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/NavigationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/NavigationDestinationUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;`, `Lcom/linkedin/android/profile/components/view/Navigation;`. See the model inventory for field types.

<a id="bc0d2182d5669d4e"></a>

## onImageLoadEnded

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/LiDocumentViewer$5;->onImageLoadEnded(Ljava/lang/String;ZLjava/util/Map;I)V
```


<a id="dfbe3dc921afef9b"></a>

## fetchImageManifest

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/LiDocumentViewer;->fetchImageManifest(Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/documentmanifest/ImageManifest;`. See the model inventory for field types.

<a id="da164a62f4b52c18"></a>

## fetchPrimaryManifest

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/LiDocumentViewer;->fetchPrimaryManifest(Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/documentmanifest/MasterManifest;`. See the model inventory for field types.

<a id="9da826efaeab1041"></a>

## loadImageManifest

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/documentviewer/compose/DocumentImageLoader;->loadImageManifest(Ljava/lang/String;Lcom/linkedin/android/documentviewer/compose/DocumentImageLoader$loadManifestImages$1;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/documentmanifest/ImageManifest;`. See the model inventory for field types.

<a id="0e5cd55456c9892e"></a>

## loadMasterManifest

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/documentviewer/compose/DocumentImageLoader;->loadMasterManifest(Lcom/linkedin/android/documentviewer/compose/source/Source;Lcom/linkedin/android/documentviewer/compose/DocumentImageLoader$loadManifestImages$1;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/documentmanifest/MasterManifest;`. See the model inventory for field types.

<a id="6c37bf555d15f5a0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/compose/DocumentPlayerPoolImpl;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/documentviewer/compose/DocumentPlayerConfig;)V
```


<a id="9c481a13a3c7753e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/compose/tracking/DocumentTracker;-><init>(Lcom/linkedin/android/litrackinglib/metric/Tracker;ILcom/linkedin/android/tracking/sensor/MetricsSensor;Z)V
```

Model declarations: `Lcom/linkedin/android/litrackinggrpc/generated/proto/com/linkedin/events/media/generic/MediaOperationType;`. See the model inventory for field types.

<a id="6f78509f72c019ff"></a>

## onDocumentVisible

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/compose/tracking/DocumentTracker;->onDocumentVisible(Lavro/com/linkedin/documentviewer/gen/avro2pegasus/events/media/DocumentType;Lcom/linkedin/android/documentviewer/compose/source/Source;)V
```

Model declarations: `Lcom/linkedin/android/documentviewer/compose/tracking/DocumentTracker;`, `Lcom/linkedin/android/litrackinggrpc/generated/proto/com/linkedin/events/media/generic/MediaOperationLifecycle;`, `Lcom/linkedin/android/litrackinggrpc/generated/proto/com/linkedin/events/media/generic/MediaType;`. See the model inventory for field types.

<a id="7262fef70932bf9c"></a>

## onPageVisible

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/compose/tracking/DocumentTracker;->onPageVisible(Lavro/com/linkedin/documentviewer/gen/avro2pegasus/events/media/DocumentType;Lcom/linkedin/android/documentviewer/compose/source/Source;III)V
```

Model declarations: `Lcom/linkedin/android/documentviewer/compose/tracking/DocumentTracker;`, `Lcom/linkedin/android/litrackinggrpc/generated/proto/com/linkedin/events/media/ScalingType;`, `Lcom/linkedin/android/litrackinggrpc/generated/proto/com/linkedin/events/media/generic/MediaType;`. See the model inventory for field types.

<a id="d6864d1ccc82ae56"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/core/DocumentLoaderImpl;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/documentviewer/core/BitmapPool;Lcom/linkedin/android/lixclient/LixListFragment$$ExternalSyntheticLambda1;Lcom/linkedin/android/documentviewer/core/DocumentLoaderConfig;Lcom/linkedin/android/litrackinglib/metric/Tracker;)V
```


<a id="7269d270512833f1"></a>

## load

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/documentviewer/core/DocumentLoaderImpl;->load(Lcom/google/android/gms/auth/zzg;)V
```

Central routes: `MEDIA_ASSET_STATUS_DASH`.
Model declarations: `Lcom/linkedin/android/documentviewer/core/DocumentViewer;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaAssetStatus;`, `Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;`. See the model inventory for field types.
