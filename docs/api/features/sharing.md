# sharing: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [provideShareShortcut](#a02e44fa4f9f4d1d) | arg0: android.content.Context, arg1: com.linkedin.android.home.HomeIntent, arg2: com.linkedin.android.infra.navigation.DeeplinkNavigationIntent, arg3: com.linkedin.android.infra.network.I18NManager |  |
| [<clinit>](#3274cebfcb1b3fe3) |  |  |
| [handleShareResponse](#6ce3e3a9d2b77138) | arg0: com.linkedin.android.architecture.data.Resource, arg1: com.linkedin.android.sharing.compose.dash.ShareData, arg2: com.linkedin.android.sharing.framework.SharePostData, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [run](#97a29d9b50470ca9) |  |  |
| [fetchShareDataStoreForMediaFromCache](#58f925c1d5b34c0f) | arg0: com.linkedin.android.fission.interfaces.FissionTransaction |  |
| [fetchShareDataStoreFromCache](#e36c527b819a7b6e) | arg0: com.linkedin.android.fission.interfaces.FissionTransaction |  |
| [doRun](#2fea1796edd0b511) |  |  |
| [onChanged](#b87dd4f8abd10078) | arg0: int, arg1: int, arg2: java.lang.Object |  |
| [onEvent](#ab5862074eea0796) | arg0: java.lang.Object |  |
| [createNewShare](#0cbf52707b6ef499) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.ShareForCreate, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.util.Set |  |
| [deleteShareByUrn](#26fa590c27bf2fa7) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.ShareLifeCycleState, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.util.Set |  |
| [partiallyUpdateShare](#7df230827b259156) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.ShareForUpdateWithId, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.util.Set |  |
| [getDraftResultLiveDataV2](#efc300339e862898) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getRefineResultLiveData](#b8b8d962ca13ba0c) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.RefineMode, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [publishNewRepost](#d72fbbd579b77ef0) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SocialActivityCounts, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [onClick](#607623e2d9627b7a) | arg0: android.view.View |  |
| [onClick](#2fcd6e252b69fe09) | arg0: android.view.View |  |
| [<clinit>](#87fbaff73c96883d) |  |  |
| [getDataBinder](#d30feac48a1b0ff6) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#993ced5b2faba264) |  |  |
| [getDataBinder](#028ade777b5727a0) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#49efa3acb0c06107) |  | voyagerContentcreationDashPolls.4c67dc63d5d4cfcaf63302bfefe7b8f5, voyagerContentcreationDashShareDetails.95e4ec6a70a887d319e2cef4fca4700a, voyagerContentcreationDashSharePreviews.272c771715d3b231b34514af90ead86b, voyagerContentcreationDashSharebox.195a2ac9dd549b7b52fcf58014c6f480, voyagerContentcreationDashSharebox.6914d9f6b811c177a21d51535f5c05f4, voyagerContentcreationDashShares.14eb3970f345c9c1128e0d57197cbf55, voyagerContentcreationDashShares.3f82a2271a8c6a93dae7661d0e57ed26, voyagerContentcreationDashShares.6fc7c2a2cc5151c287f05d5e3a6303a3, voyagerContentcreationDashShares.b204104430581f83625ea92a74bf7aa4, voyagerContentcreationDashUpdateUrlPreview.0891457da461730e024a24803ff8e1e7, voyagerContentcreationDashWritingAssistant.64e866d0433e1bcce86a1f764ef1b85f, voyagerFeedDashPollsPollSummary.10244461333ea4d87e8177aa97aebc24, voyagerSearchDashSharing.021133d38b88a4f99207a95d715275cb, voyagerSearchDashSharing.1d0bb4f9645f6fd900da9443b7ebda15 |
| [<init>](#9c61e9a2511ea113) |  |  |
| [updateUrlPreviewByUrl](#5b4510a5e696eddb) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.IngestedContentAuthorizedEntityForInput | voyagerContentcreationDashUpdateUrlPreview.0891457da461730e024a24803ff8e1e7 |
| [updateShareboxInitToServer](#b3b37b443c332366) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: androidx.lifecycle.MutableLiveData |  |
| [<clinit>](#c7e3dc9816d96344) |  | CONTENT_CREATION_SHAREBOX_INITIATION |
| [invoke](#d06556a16fe93f86) | arg0: java.lang.Object | voyagerIdentityDashGameConnectionReactions.b14f20ba1b5d381788249c33dfd38442 |
| [<init>](#f737ae25dd7ead3a) | arg0: com.linkedin.android.infra.data.FlagshipDataManager | CONTENT_CREATION_DASH_TRANSACTIONAL_ACTIONS |
| [onClick](#16fd82604063033a) | arg0: android.view.View |  |
| [writeUpdateToCache$2](#2a98c1251b62977a) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update |  |
| [onChanged](#def39cf12a94473c) | arg0: java.lang.Object |  |
| [onEvent](#a748b58a7e639225) | arg0: java.lang.Object |  |
| [onEvent](#77ae2420322e118c) | arg0: java.lang.Object |  |
| [onViewCreated](#a3dd860dcb4726a4) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [setupShareboxInitalization](#7329dbcafe4a3f95) |  |  |
| [onEvent](#57f2e3eb54fe0d4e) | arg0: java.lang.Object |  |
| [<init>](#7f1413da131063a0) | arg0: com.linkedin.android.sharing.pages.copypaste.CopyPasteClipDataHelper, arg1: com.linkedin.android.sharing.framework.SharingDataUtils, arg2: com.linkedin.android.sharing.framework.DetourDataManager, arg3: java.lang.String, arg4: com.linkedin.android.infra.tracking.PageInstanceRegistry |  |
| [<init>](#b65bd630d1d9839b) | arg0: com.linkedin.android.sharing.pages.shareboxinitialization.ShareboxInitLegoTransformer, arg1: com.linkedin.android.sharing.pages.brandpartnership.BrandPartnershipLegoTransformer, arg2: com.linkedin.android.sharing.pages.repost.InstantRepostEducationLegoTransformer, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: com.linkedin.android.rumclient.RumSessionProvider, arg5: com.linkedin.android.promo.LegoTracker, arg6: com.linkedin.android.infra.lix.LixHelper, arg7: com.linkedin.android.pem.PemTracker, arg8: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg9: java.lang.String |  |
| [publishNewPoll](#975a03aca88c38f2) | arg0: com.linkedin.android.sharing.pages.polldetour.PollDetourState, arg1: java.lang.String, arg2: java.util.ArrayList, arg3: androidx.lifecycle.MutableLiveData, arg4: int, arg5: com.linkedin.android.pegasus.gen.common.Urn |  |
| [onClick](#ddb087b64db93b4c) | arg0: android.view.View |  |
| [onClick](#57793324aa9ee9bc) | arg0: android.view.View |  |
| [onEvent](#7d985cae41330f4c) | arg0: java.lang.Object |  |
| [onEvent](#842a09592850cd58) | arg0: java.lang.Object |  |
| [getRequestForPage](#1cc9a3faac0a082e) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerContentcreationDashSharePreviews.272c771715d3b231b34514af90ead86b |
| [<init>](#7175601399c4d8a9) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.sharing.graphql.SharingGraphQLClient, arg4: java.lang.String, arg5: com.linkedin.android.tracking.sensor.MetricsSensor, arg6: com.linkedin.android.pem.PemTracker |  |
| [getDataManagerRequest](#2eae43fecf75d3b6) |  | voyagerContentcreationDashSharebox.6914d9f6b811c177a21d51535f5c05f4 |
| [<init>](#86472d4723ee2c9a) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.sharing.graphql.SharingGraphQLClient, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.Origin, arg5: java.lang.String, arg6: com.linkedin.android.tracking.sensor.MetricsSensor, arg7: com.linkedin.android.pem.PemTracker |  |
| [getDataManagerRequest](#8f9ec1e957f9a411) |  | voyagerContentcreationDashSharebox.195a2ac9dd549b7b52fcf58014c6f480 |
| [onViewCreated](#9b490a4357551693) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<clinit>](#a3e3228267c341c2) |  |  |
| [getDataBinder](#3c472ef8c8eaab89) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="a02e44fa4f9f4d1d"></a>

## provideShareShortcut

DEX: `classes4.dex`. Return: `android.content.pm.ShortcutInfo`.

```text
Lcom/linkedin/android/sharing/SharingApplicationModule;->provideShareShortcut(Landroid/content/Context;Lcom/linkedin/android/home/HomeIntent;Lcom/linkedin/android/infra/navigation/DeeplinkNavigationIntent;Lcom/linkedin/android/infra/network/I18NManager;)Landroid/content/pm/ShortcutInfo;
```


<a id="3274cebfcb1b3fe3"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/DetourDataUtils;-><clinit>()V
```


<a id="6ce3e3a9d2b77138"></a>

## handleShareResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/ShareComposeNewPostFeature;->handleShareResponse(Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/sharing/compose/dash/ShareData;Lcom/linkedin/android/sharing/framework/SharePostData;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttributeDataForCreate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttributeForCreate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModelForCreate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/LifecycleState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Share;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/UnpublishedState;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponse;`, `Lcom/linkedin/android/sharing/compose/dash/ShareData;`. See the model inventory for field types.

<a id="97a29d9b50470ca9"></a>

## run

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/ShareDataStoreManager$$ExternalSyntheticLambda0;->run()V
```


<a id="58f925c1d5b34c0f"></a>

## fetchShareDataStoreForMediaFromCache

DEX: `classes6.dex`. Return: `com.linkedin.android.sharing.compose.dash.ShareDataStoreForMedia`.

```text
Lcom/linkedin/android/sharing/framework/ShareDataStoreManager;->fetchShareDataStoreForMediaFromCache(Lcom/linkedin/android/fission/interfaces/FissionTransaction;)Lcom/linkedin/android/sharing/compose/dash/ShareDataStoreForMedia;
```


<a id="e36c527b819a7b6e"></a>

## fetchShareDataStoreFromCache

DEX: `classes6.dex`. Return: `com.linkedin.android.sharing.compose.dash.ShareDataStore`.

```text
Lcom/linkedin/android/sharing/framework/ShareDataStoreManager;->fetchShareDataStoreFromCache(Lcom/linkedin/android/fission/interfaces/FissionTransaction;)Lcom/linkedin/android/sharing/compose/dash/ShareDataStore;
```


<a id="2fea1796edd0b511"></a>

## doRun

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/ShareProcessingStatusPoller;->doRun()V
```


<a id="b87dd4f8abd10078"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/ShareStatusFeature$2;->onChanged(IILjava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/sharing/compose/dash/ShareData;`, `Lcom/linkedin/android/sharing/framework/ShareSuccessViewData;`. See the model inventory for field types.

<a id="ab5862074eea0796"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/sharing/framework/ShareStatusFeature$3;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionResultViewData;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;`, `Lcom/linkedin/android/trust/reporting/StepViewData;`. See the model inventory for field types.

<a id="0cbf52707b6ef499"></a>

## createNewShare

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/sharing/framework/UGCPostRepositoryImpl;->createNewShare(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareForCreate;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;)Landroidx/lifecycle/LiveData;
```


<a id="26fa590c27bf2fa7"></a>

## deleteShareByUrn

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/sharing/framework/UGCPostRepositoryImpl;->deleteShareByUrn(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareLifeCycleState;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;)Landroidx/lifecycle/LiveData;
```


<a id="7df230827b259156"></a>

## partiallyUpdateShare

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/sharing/framework/UGCPostRepositoryImpl;->partiallyUpdateShare(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareForUpdateWithId;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;)Landroidx/lifecycle/LiveData;
```


<a id="efc300339e862898"></a>

## getDraftResultLiveDataV2

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/sharing/framework/WritingAssistantEditorHelper;->getDraftResultLiveDataV2(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`. See the model inventory for field types.

<a id="b8b8d962ca13ba0c"></a>

## getRefineResultLiveData

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/sharing/framework/WritingAssistantEditorHelper;->getRefineResultLiveData(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/RefineMode;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModelForInput$Builder;`. See the model inventory for field types.

<a id="d72fbbd579b77ef0"></a>

## publishNewRepost

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/repost/ShareRepostFeature;->publishNewRepost(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/repost/Repost$Builder;`. See the model inventory for field types.

<a id="607623e2d9627b7a"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/util/SharingPreviewDataUtil$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/97457`.

<a id="2fcd6e252b69fe09"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/util/SharingPreviewDataUtil$2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a564109`.

<a id="87fbaff73c96883d"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="d30feac48a1b0ff6"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/sharing/framework/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="993ced5b2faba264"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/framework/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="028ade777b5727a0"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/sharing/framework/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="49efa3acb0c06107"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/graphql/SharingGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerContentcreationDashPolls.4c67dc63d5d4cfcaf63302bfefe7b8f5`, `voyagerContentcreationDashShareDetails.95e4ec6a70a887d319e2cef4fca4700a`, `voyagerContentcreationDashSharePreviews.272c771715d3b231b34514af90ead86b`, `voyagerContentcreationDashSharebox.195a2ac9dd549b7b52fcf58014c6f480`, `voyagerContentcreationDashSharebox.6914d9f6b811c177a21d51535f5c05f4`, `voyagerContentcreationDashShares.14eb3970f345c9c1128e0d57197cbf55`, `voyagerContentcreationDashShares.3f82a2271a8c6a93dae7661d0e57ed26`, `voyagerContentcreationDashShares.6fc7c2a2cc5151c287f05d5e3a6303a3`, `voyagerContentcreationDashShares.b204104430581f83625ea92a74bf7aa4`, `voyagerContentcreationDashUpdateUrlPreview.0891457da461730e024a24803ff8e1e7`, `voyagerContentcreationDashWritingAssistant.64e866d0433e1bcce86a1f764ef1b85f`, `voyagerFeedDashPollsPollSummary.10244461333ea4d87e8177aa97aebc24`, `voyagerSearchDashSharing.021133d38b88a4f99207a95d715275cb`, `voyagerSearchDashSharing.1d0bb4f9645f6fd900da9443b7ebda15`.

<a id="9c61e9a2511ea113"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/graphql/SharingGraphQLClient;-><init>()V
```


<a id="5b4510a5e696eddb"></a>

## updateUrlPreviewByUrl

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/sharing/graphql/SharingGraphQLClient;->updateUrlPreviewByUrl(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/IngestedContentAuthorizedEntityForInput;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `url` | `parameter:arg0` | Unknown |
| `authorizedEntity` | `register:v4` | Unknown |

Persisted queries: `voyagerContentcreationDashUpdateUrlPreview.0891457da461730e024a24803ff8e1e7`.
Response fields: `contentcreationDashUpdateUrlPreviewByUrl`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/UpdateUrlPreview;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="b3b37b443c332366"></a>

## updateShareboxInitToServer

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/ShareboxInitUpdateUtils;->updateShareboxInitToServer(Lcom/linkedin/android/tracking/v2/event/PageInstance;Landroidx/lifecycle/MutableLiveData;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/CommentControl$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/CommentControl;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Container$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Container;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ContainerVisibility$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ContainerVisibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Sharebox$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareboxMenuItem$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Visibility$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Visibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/VisibilityData$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/VisibilityData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/VisibilityDataForWrite$Builder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`. See the model inventory for field types.

<a id="c7e3dc9816d96344"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/SharingPagesRoutes;-><clinit>()V
```

Central routes: `CONTENT_CREATION_SHAREBOX_INITIATION`.

<a id="d06556a16fe93f86"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/sharing/pages/afterpost/AfterPostNBAFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(register:v8)` | Unknown |
| `targetMemberUrn` | `toString(register:v7)` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionReactions.b14f20ba1b5d381788249c33dfd38442`.
Response fields: `doGetSummaryByTargetMemberIdentityDashGameConnectionReactions`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameCompletionAttributes;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionReactionSummary;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/PlayerDetailsUnion;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="f737ae25dd7ead3a"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/afterpost/AfterPostNBARepository;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```

Central routes: `CONTENT_CREATION_DASH_TRANSACTIONAL_ACTIONS`.

<a id="16fd82604063033a"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/brandpartnership/UnifiedSettingsBrandPartnershipPresenter$createBrandPartnershipLearnMoreString$content$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1627083`.

<a id="2a98c1251b62977a"></a>

## writeUpdateToCache$2

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/compose/ShareComposeEditPostFeature;->writeUpdateToCache$2(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;)V
```


<a id="def39cf12a94473c"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/compose/ShareComposeFragment$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/CommentControl;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Container;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ContainerVisibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareboxMenuItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Visibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/VisibilityData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/commentary/CommentaryComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LargeSingleVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`, `Lcom/linkedin/android/sharing/pages/preview/PreviewViewData;`, `Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitViewData;`. See the model inventory for field types.

<a id="a748b58a7e639225"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/sharing/pages/compose/ShareComposeFragment$34;->onEvent(Ljava/lang/Object;)Z
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/97457`.

<a id="77ae2420322e118c"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/sharing/pages/compose/ShareComposeFragment$4;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttributeData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/GuiderPromptTextClickBehavior;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/actor/ActorComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetVisibility;`, `Lcom/linkedin/android/sharing/framework/WritingAssistantFeature;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a564109`.

<a id="a3dd860dcb4726a4"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/compose/ShareComposeFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ImageReference;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Container;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadUseCase;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`, `Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitViewData;`. See the model inventory for field types.

<a id="7329dbcafe4a3f95"></a>

## setupShareboxInitalization

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/compose/ShareComposeFragment;->setupShareboxInitalization()V
```

Model declarations: `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`. See the model inventory for field types.

<a id="57f2e3eb54fe0d4e"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/sharing/pages/compose/writingassistant/WritingAssistantManager$1;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/WritingAssistantContent;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`. See the model inventory for field types.

<a id="7f1413da131063a0"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/copypaste/CopyPasteFeature;-><init>(Lcom/linkedin/android/sharing/pages/copypaste/CopyPasteClipDataHelper;Lcom/linkedin/android/sharing/framework/SharingDataUtils;Lcom/linkedin/android/sharing/framework/DetourDataManager;Ljava/lang/String;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;)V
```


<a id="b65bd630d1d9839b"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/lego/SharingLegoFeature;-><init>(Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitLegoTransformer;Lcom/linkedin/android/sharing/pages/brandpartnership/BrandPartnershipLegoTransformer;Lcom/linkedin/android/sharing/pages/repost/InstantRepostEducationLegoTransformer;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/promo/LegoTracker;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;)V
```


<a id="975a03aca88c38f2"></a>

## publishNewPoll

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/polldetour/PollDetourManager;->publishNewPoll(Lcom/linkedin/android/sharing/pages/polldetour/PollDetourState;Ljava/lang/String;Ljava/util/ArrayList;Landroidx/lifecycle/MutableLiveData;ILcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PollInputForInput$Builder;`, `Lcom/linkedin/android/sharing/pages/polldetour/PollDurationData;`. See the model inventory for field types.

<a id="ddb087b64db93b4c"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/schedulepost/SchedulePostBottomSheetPresenter$$ExternalSyntheticLambda1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1347212`.

<a id="57793324aa9ee9bc"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/schedulepost/SchedulePostBottomSheetViewInteractionHelper$getUnsupportedScheduledPostDescriptionSpan$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1347212`.

<a id="7d985cae41330f4c"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/sharing/pages/schedulepost/SchedulePostDetailFragment$setupObservers$3;->onEvent(Ljava/lang/Object;)Z
```


<a id="842a09592850cd58"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/sharing/pages/schedulepost/SchedulePostManagementFragment$deletePostObserver$2;->onEvent(Ljava/lang/Object;)Z
```


<a id="1cc9a3faac0a082e"></a>

## getRequestForPage

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/sharing/pages/schedulepost/SchedulePostManagementRequestProvider;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `shareLifeCycleState` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareLifeCycleState;->SCHEDULED Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareLifeCycleState;` | Unknown |
| `count` | `valueOf(parameter:arg1)` | Unknown |
| `organizationActorUrn` | `register:v5` | Unknown |
| `start` | `register:v4` | Unknown |

Persisted queries: `voyagerContentcreationDashSharePreviews.272c771715d3b231b34514af90ead86b`.
Response fields: `contentcreationDashSharePreviewsByShareLifeCycleState`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareLifeCycleState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/SharePreview;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="7175601399c4d8a9"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitRepository$ShareboxInitFetchForUgcRequestProvider;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/sharing/graphql/SharingGraphQLClient;Ljava/lang/String;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/pem/PemTracker;)V
```


<a id="2eae43fecf75d3b6"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitRepository$ShareboxInitFetchForUgcRequestProvider;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `ugcUrn` | `field:Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitRepository$ShareboxInitFetchForUgcRequestProvider;->ugcUrn Ljava/lang/String;` | Unknown |

Persisted queries: `voyagerContentcreationDashSharebox.6914d9f6b811c177a21d51535f5c05f4`.
Response fields: `doFetchShareboxForUgcContentcreationDashSharebox`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Sharebox;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="86472d4723ee2c9a"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitRepository$ShareboxInitFetchRequestProvider;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/sharing/graphql/SharingGraphQLClient;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;Ljava/lang/String;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/pem/PemTracker;)V
```


<a id="8f9ec1e957f9a411"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitRepository$ShareboxInitFetchRequestProvider;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `origin` | `field:Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitRepository$ShareboxInitFetchRequestProvider;->origin Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;` | Unknown |
| `organizationActorUrn` | `register:v2` | Unknown |

Persisted queries: `voyagerContentcreationDashSharebox.195a2ac9dd549b7b52fcf58014c6f480`.
Response fields: `doFetchShareboxWithDraftContentcreationDashSharebox`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Sharebox;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitRepository$ShareboxInitFetchRequestProvider;`. See the model inventory for field types.

<a id="9b490a4357551693"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/unifiedsettings/UnifiedSettingsGroupsVisibilityFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ContainerVisibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Visibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/VisibilityData;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`. See the model inventory for field types.

<a id="a3e3228267c341c2"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/sharing/pages/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="3c472ef8c8eaab89"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/sharing/pages/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
