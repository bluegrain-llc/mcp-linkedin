# gdprnotice: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [checkDownloadUrlAndDownload](#1911a56623c50205) | arg0: com.linkedin.android.pegasus.merged.gen.documentcontent.Document, arg1: android.content.Context, arg2: com.linkedin.android.feed.framework.plugin.document.DocumentDownloader$DocumentDownloaderTrackingListener, arg3: java.lang.String | MEDIA_ASSET_STATUS_V2 |
| [fetchUserId](#ade03c37f8d2f12f) | arg0: com.linkedin.android.liauthlib.network.HttpOperationListener |  |
| [handleAction](#2ab1bb273af7dd5f) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: com.linkedin.android.infra.shared.statefulbutton.StatefulButtonUseCase |  |
| [onCompleted](#1e405db6f56c0360) |  |  |
| [onError](#f0f5e2c8d542be56) | arg0: io.grpc.StatusRuntimeException |  |
| [scanAndDownload](#c8e43fae1b17bffa) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.merged.gen.documentcontent.Document, arg2: android.content.Context, arg3: com.linkedin.android.feed.framework.plugin.document.DocumentDownloader$DocumentDownloaderTrackingListener, arg4: java.lang.String |  |

<a id="1911a56623c50205"></a>

## checkDownloadUrlAndDownload

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/gdprnotice/GdprNoticeManager;->checkDownloadUrlAndDownload(Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;Landroid/content/Context;Lcom/linkedin/android/feed/framework/plugin/document/DocumentDownloader$DocumentDownloaderTrackingListener;Ljava/lang/String;)V
```

Central routes: `MEDIA_ASSET_STATUS_V2`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaAssetStatus;`, `Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;`. See the model inventory for field types.

<a id="ade03c37f8d2f12f"></a>

## fetchUserId

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/gdprnotice/GdprNoticeManager;->fetchUserId(Lcom/linkedin/android/liauthlib/network/HttpOperationListener;)V
```

Path/URL literals (presence does not prove endpoint use): `/uas/auth`, `https://www.linkedin.com`.

<a id="2ab1bb273af7dd5f"></a>

## handleAction

DEX: `classes6.dex`. Return: `com.linkedin.android.infra.statefulbutton.StatefulButtonInfo`.

```text
Lcom/linkedin/android/gdprnotice/GdprNoticeManager;->handleAction(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/infra/shared/statefulbutton/StatefulButtonUseCase;)Lcom/linkedin/android/infra/statefulbutton/StatefulButtonInfo;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/DirectionalEntityRelationship$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/DirectionalEntityRelationship;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/DirectionalRelationshipDataUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/DirectionalRelationshipDataUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/FollowRelationship$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/FollowRelationship;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;`. See the model inventory for field types.

<a id="1e405db6f56c0360"></a>

## onCompleted

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/gdprnotice/GdprNoticeManager;->onCompleted()V
```


<a id="f0f5e2c8d542be56"></a>

## onError

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/gdprnotice/GdprNoticeManager;->onError(Lio/grpc/StatusRuntimeException;)V
```


<a id="c8e43fae1b17bffa"></a>

## scanAndDownload

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/gdprnotice/GdprNoticeManager;->scanAndDownload(Ljava/lang/String;Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;Landroid/content/Context;Lcom/linkedin/android/feed/framework/plugin/document/DocumentDownloader$DocumentDownloaderTrackingListener;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;`. See the model inventory for field types.
