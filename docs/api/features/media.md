# media: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invokeSuspend](#52d6a44fe4d7c82a) | arg0: java.lang.Object |  |
| [run](#bd083fa811b46c3d) |  |  |
| [<clinit>](#da782a5555be4e59) |  |  |
| [provideDocumentLoader](#c90d0672f0807cdd) | arg0: android.content.Context, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: com.linkedin.android.litrackinglib.metric.Tracker |  |
| [provideMediaAssetManagersFactory](#53106073cc6ea902) | arg0: android.content.Context, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.litrackinglib.metric.Tracker, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg5: com.linkedin.android.infra.network.I18NManager, arg6: com.linkedin.android.networking.NetworkClient, arg7: com.linkedin.android.networking.interfaces.RequestFactory, arg8: com.linkedin.android.media.player.media.MediaCache, arg9: com.linkedin.android.tracking.sensor.MetricsSensor, arg10: com.linkedin.android.media.player.media.PlaylistMediaFetcher, arg11: java.util.concurrent.ExecutorService, arg12: com.linkedin.android.media.player.PlaybackHistoryManager, arg13: android.os.Handler, arg14: com.linkedin.android.imageloader.interfaces.ImageLoader, arg15: com.linkedin.android.image.loader.ImageLoader, arg16: com.linkedin.android.infra.lix.LixHelper, arg17: com.linkedin.android.media.player.otel.MediaTracer |  |
| [provideMediaIngester](#65aa37739a56eef9) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.NetworkEngine, arg2: java.util.concurrent.ThreadPoolExecutor, arg3: com.linkedin.android.networking.AppConfig, arg4: com.linkedin.android.networking.interfaces.InternationalizationApi, arg5: com.linkedin.android.networking.interfaces.RequestFactory, arg6: com.linkedin.android.infra.data.FlagshipDataManager, arg7: com.linkedin.android.imageloader.interfaces.ImageLoader, arg8: com.linkedin.android.litrackinglib.metric.Tracker, arg9: com.linkedin.android.media.ingester.MediaIngesterConfig, arg10: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg11: com.linkedin.android.tracking.sensor.MetricsSensor, arg12: com.linkedin.android.pem.PemTracker, arg13: com.linkedin.android.infra.lix.LixHelper |  |
| [invoke](#10c79ca84620271d) |  | DASH_MEDIA_TRANSCRIPTS |
| [<clinit>](#463467a086f7f915) |  |  |
| [onChanged](#0851c0dab7581ba9) | arg0: java.lang.Object |  |
| [fetchAndParseCaptionsBlocking](#2bde54e8e46b1445) | arg0: android.net.Uri, arg1: com.linkedin.android.pegasus.merged.gen.videocontent.CaptionFormat |  |
| [onBind](#fe3fd76c8376620d) | arg0: androidx.databinding.ViewDataBinding |  |
| [<clinit>](#48583d84cb1b2055) |  | MEDIA_UPLOAD_METADATA_DASH |
| [subscribeToCvcUpdates](#179e12690ee0b7fa) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: boolean |  |
| [subscribeRealtimeUpdate](#db4d88523874f920) |  |  |
| [<clinit>](#3bd3d23ffbfd6d25) |  |  |
| [updateLocalTranscripts](#90bbc1f5bf37a65b) | arg0: com.linkedin.android.pegasus.merged.gen.videocontent.VideoPlayMetadata, arg1: java.util.List |  |
| [<init>](#10124d9a8f798fad) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: int, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg3: com.linkedin.android.media.framework.repository.MediaStatusDashRepositoryImpl, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#54b2aae4e004dc6e) |  | MEDIA_ASSET_STATUS_DASH |
| [observeMediaAssetStatus](#e45f37974122ab37) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: int, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#f4197e0dd08b1896) | arg0: android.content.Context, arg1: com.linkedin.android.infra.data.FlagshipSharedPreferences |  |
| [getC2paUrlSpan](#2f8e2bc05765bf61) |  |  |
| [getImageViewModelFromMedia](#342cd3f254939e74) | arg0: com.linkedin.android.media.framework.Media, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.image.ScalingType, arg2: java.lang.Double |  |
| [<clinit>](#413f8485da1e5c6c) |  |  |
| [getDataBinder](#ed5ac25381b28762) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#786b4d256102ec19) |  |  |
| [getDataBinder](#df301bb094b20468) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [onResponse](#66ec8160d61a62b9) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [checkVirusScanStatus](#074fd2192d84a3c0) | arg0: com.linkedin.android.media.framework.virusscan.VirusScanRequest | MEDIA_ASSETS_SCAN_STATUS_DASH |
| [<clinit>](#dbd679113a34f32f) |  | voyagerFeedDashOrganizationalPageUpdates.1d1fb616bb77ec0555550e4a42517425, voyagerFeedDashProfileContentViewModels.5cd79f01114a0cafbc583fc6c769e6b3, voyagerFeedDashUpdates.594fb42d7a2c0b0237397878761d9fe7, voyagerFeedDashVideoThemes.1ec106f1e3007bbd8a019c0e2bfda939, voyagerFeedDashVideoThemes.5d2ebc70c5db3b86ea387c5d404f530b, voyagerFeedDashVideoThemes.d4a6a524ec6ed488dc9abad4e719d1a5, voyagerFeedDashVideoUpdates.2bc33e3071603be8d936766a50e7f87b, voyagerFeedDashVideoUpdates.6328455c648f89912e0c4754a1c5cc3d, voyagerIdentityDashProfilePhotoGeneration.178e7ce780ce445f139c6cd4a706c6a4, voyagerVideoDashMediaAutogeneratedTranscripts.b4baffde43d8235cdc2d4e284de739e1 |
| [<init>](#7e7f715950204661) |  |  |
| [videoUpdatesV2](#1f66d14be3feddc9) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.video.feed.VideoUseCase, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.Integer, arg4: java.lang.Integer, arg5: java.lang.String, arg6: java.lang.String, arg7: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SortOrder, arg8: java.lang.String, arg9: com.linkedin.android.pegasus.dash.gen.voyager.dash.video.feed.ThemedVideoFeedEntryPoint | voyagerFeedDashVideoUpdates.2bc33e3071603be8d936766a50e7f87b |
| [validateImage$media_ingester](#ce3fc76f57daf9c4) | arg0: com.linkedin.gen.avro2pegasus.events.common.media.MediaContentCreationUseCase, arg1: com.linkedin.android.media.ingester.metadata.ImageMetadata |  |
| [<init>](#e78c62b6ecc47d9c) | arg0: android.content.Context, arg1: com.linkedin.android.networking.AppConfig, arg2: com.linkedin.android.media.ingester.MediaIngesterConfig, arg3: com.linkedin.android.networking.NetworkClient, arg4: com.linkedin.android.networking.util.AdaptiveNetworkExecutor, arg5: com.linkedin.android.networking.interfaces.RequestFactory, arg6: com.linkedin.android.liauthlib.sso.LiSSOHelper$1, arg7: com.linkedin.android.documentviewer.compose.DocumentImageLoader, arg8: com.linkedin.android.litrackinglib.metric.Tracker, arg9: com.linkedin.android.imageloader.interfaces.ImageLoader, arg10: com.linkedin.android.tracking.sensor.MetricsSensor |  |
| [extract](#bc32e866c5d554e3) | arg0: android.net.Uri |  |
| [getTargetCompressionFormat](#17d0bd0fdb33b491) | arg0: java.lang.String |  |
| [shouldPreprocess](#f4f2eac1ab962826) | arg0: android.net.Uri, arg1: com.linkedin.android.media.ingester.metadata.ImageMetadata, arg2: android.graphics.Bitmap, arg3: int, arg4: java.util.List, arg5: float |  |
| [<clinit>](#2285fc3001eeb827) |  |  |
| [getTargetVideoFormat](#5bf4df60e75f2e9a) | arg0: android.net.Uri, arg1: int, arg2: int, arg3: java.util.List, arg4: com.linkedin.android.media.ingester.Position |  |
| [hasUnsupportedTrackFormat](#626d4d5a74491ff6) | arg0: android.net.Uri, arg1: int |  |
| [transformVideo](#1251a8c4a3d087f9) | arg0: java.lang.String, arg1: android.net.Uri, arg2: java.lang.String, arg3: android.media.MediaFormat, arg4: android.net.Uri, arg5: java.util.List, arg6: int, arg7: boolean, arg8: com.linkedin.android.media.ingester.Position, arg9: long, arg10: long, arg11: com.linkedin.android.litr.TransformationListener |  |
| [invoke](#0c73c7ab8b7270c3) | arg0: java.lang.Object | voyagerVideoDashMediaAutogeneratedTranscripts.b4baffde43d8235cdc2d4e284de739e1 |
| [<init>](#542b99e019648737) | arg0: java.lang.String, arg1: com.linkedin.android.perf.commons.HurlStack |  |
| [completeLbpPurchase](#3af01a6aa17f21e6) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String, arg2: java.lang.String, arg3: com.android.billingclient.api.Purchase, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.guide.GuidePromptFetcherRepository$$ExternalSyntheticLambda0 |  |
| [completeSkuSwitch](#48f82a7d95245579) | arg0: com.linkedin.android.paymentslibrary.gpb.lbp.models.SwitchSkuRequest, arg1: java.lang.String, arg2: com.android.billingclient.api.Purchase, arg3: com.linkedin.android.guide.GuidePromptFetcherRepository$$ExternalSyntheticLambda0 |  |
| [parseErrorResponse](#9aa68b51943d2f4c) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#d73da40907723e1d) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [prepareLbpPurchase](#e92ce6c947544999) | arg0: java.lang.String, arg1: com.linkedin.android.paymentslibrary.gpb.lbp.models.LbpGpbPurchaseRequest, arg2: com.linkedin.android.paymentslibrary.gpb.lbp.LbpPreparePurchaseListener |  |
| [prepareSkuSwitch](#3351dcc4b934a73a) | arg0: com.linkedin.android.paymentslibrary.gpb.lbp.models.SwitchSkuRequest, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pem.PemTrackerImpl$$ExternalSyntheticLambda7 |  |
| [uploadTrackingEvent](#71bb674177f9897c) | arg0: byte[], arg1: boolean |  |
| [<clinit>](#08eeb61e94d06c3b) |  |  |
| [invokeSuspend](#5b00e31090405fd6) | arg0: java.lang.Object | MEDIA_UPLOAD_METADATA_DASH |
| [onCompleted](#c58f54c1b9e64ba7) | arg0: java.util.List |  |
| [submitMultiPartFormDataUpload](#d594b0ed7b306a29) | arg0: android.net.Uri, arg1: com.linkedin.android.pegasus.gen.mediauploader.MediaUploadMetadata, arg2: java.lang.String, arg3: java.lang.String, arg4: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [<init>](#cb6996bbbffe10bc) | arg0: android.content.Context, arg1: com.linkedin.android.networking.AppConfig, arg2: com.linkedin.android.networking.NetworkClient, arg3: com.linkedin.android.networking.interfaces.RequestFactory, arg4: com.linkedin.android.litrackinglib.metric.Tracker, arg5: com.linkedin.android.tracking.sensor.MetricsSensor, arg6: com.linkedin.android.media.ingester2.MediaIngesterConfig |  |
| [extractMetadata](#da6a3e4792c31a9b) | arg0: android.net.Uri, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [<init>](#3802ff1b4bd9c7fa) | arg0: android.content.Context, arg1: com.squareup.tape2.QueueFile$Builder, arg2: com.google.android.play.integrity.internal.ax, arg3: com.linkedin.android.media.ingester2.util.LocalMediaUtil, arg4: boolean |  |
| [getTargetCompressionFormat](#4c0b8f22b0533179) | arg0: java.lang.String |  |
| [shouldPreprocess$media_ingester2](#d058607a4c305dbb) | arg0: android.net.Uri, arg1: com.linkedin.android.media.ingester2.metadata.ImageMetadata, arg2: android.graphics.Bitmap, arg3: com.linkedin.android.media.ingester2.request.FrameTransformParams, arg4: com.linkedin.android.media.ingester2.request.TargetFrameParams |  |
| [validateImage$media_ingester2](#25dbaf7f83b6649d) | arg0: com.linkedin.gen.avro2pegasus.events.common.media.MediaContentCreationUseCase, arg1: com.linkedin.android.media.ingester2.metadata.ImageMetadata |  |
| [<init>](#3b96eed7b495d5cd) | arg0: int |  |
| [buildTrackTransforms$suspendImpl](#b0d6faf3bf63727c) | arg0: com.linkedin.android.media.ingester2.preprocessing.VideoPreprocessor, arg1: android.net.Uri, arg2: com.linkedin.android.media.ingester2.request.PreprocessingParams, arg3: android.media.MediaFormat, arg4: java.lang.String, arg5: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [<clinit>](#5d3c8662d0ae2c26) |  |  |
| [poll](#665adeabe2e48349) | arg0: java.lang.String, arg1: int, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [onBind](#e0445664ce005aa3) | arg0: androidx.databinding.ViewDataBinding |  |
| [setTranscriptVisibility](#11a38172b54bdcae) | arg0: boolean |  |
| [onClick](#6a3bb4df0306e0c3) | arg0: android.view.View |  |
| [startRecordingVideo](#f640411e475f6791) |  |  |
| [buildDescription](#435a28c11f252c2c) | arg0: com.linkedin.android.media.framework.MediaType, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.metadata.UpdateMetadata, arg2: java.lang.String |  |
| [onSettingSelected](#cc77d7ab909a6e3f) | arg0: com.linkedin.android.dev.settings.DevSettingsListFragment |  |
| [onClick](#1933b9e40be4bcfa) | arg0: android.view.View |  |
| [getSupportedMimeTypes](#7816f96ea67e876c) |  |  |
| [onLoadWithArgument](#1ba76aab350e2d8c) | arg0: java.lang.Object |  |
| [onBind](#2ad8e6004a4dd430) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [inflateContainer](#ebb9423996533de1) | arg0: android.view.View, arg1: android.view.LayoutInflater |  |
| [<init>](#5b74cb526440629b) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: boolean, arg2: com.linkedin.android.media.pages.imageviewer.PhotoTagRepository, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#fecda167467a56b6) |  | CONTENT_CREATION_DASH |
| [handleMediaIngestionJob](#99b3d574f477314c) | arg0: java.util.ArrayList, arg1: com.linkedin.android.media.pages.detour.DetourMediaState, arg2: androidx.lifecycle.MutableLiveData, arg3: com.linkedin.android.media.ingester.job.IngestionJob, arg4: com.linkedin.android.architecture.data.Status, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: boolean |  |
| [onShareSuccess](#56ccf13df53971ea) | arg0: org.json.JSONObject, arg1: com.linkedin.android.litr.render.GlSingleFrameRenderer |  |
| [getRequestForPage](#a8f54bfad5ee82e1) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [getVideoUpdateList](#3a1f770a78e78f1e) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.video.feed.VideoUseCase, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: androidx.lifecycle.LiveData, arg3: boolean, arg4: int, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: com.linkedin.android.pegasus.gen.common.Urn, arg7: com.linkedin.android.pegasus.gen.common.Urn, arg8: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SortOrder, arg9: com.linkedin.android.pegasus.gen.common.Urn, arg10: com.linkedin.android.pegasus.dash.gen.voyager.dash.video.feed.ThemedVideoFeedEntryPoint |  |
| [handleUntagResponse](#53253a529ae4560f) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg1: boolean, arg2: androidx.lifecycle.MediatorLiveData, arg3: com.linkedin.android.architecture.data.Resource |  |
| [fetchVideoThemes](#6a30c918f4f4fdde) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.video.feed.ThemedVideoFeedEntryPoint, arg3: java.lang.String |  |
| [getVideoThemes](#2ee9e82d4adf5cff) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: java.util.List |  |
| [fetchData](#29eb854234bc1a95) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchFromDataManager](#97f3baeb6fb3f0d4) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [createCtaClickListenerFromNavigationContext](#3d97d8cf694d4386) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.media.pages.mediaviewer.UpdateMediaViewerViewData, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.navigation.FeedNavigationContext |  |
| [onChanged](#fb84a39939020439) | arg0: java.lang.Object |  |
| [onChanged](#533aa4d5ec826e81) | arg0: java.lang.Object |  |
| [confirmEdits](#c913c714e65fc469) | arg0: com.linkedin.android.media.framework.Media, arg1: java.util.List |  |
| [asPreviewMedia](#5ed6ac12586622e2) | arg0: com.linkedin.android.media.framework.Media, arg1: boolean |  |
| [onChanged](#4cfc999a569b27ba) | arg0: java.lang.Object |  |
| [<clinit>](#eaec45e1db93e3de) |  |  |
| [getDataBinder](#f91d006a36815dae) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [internalGetViewDataBinding0$8](#1512599b1cd7ecc9) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [invoke](#14cc2bef20b5be89) |  |  |
| [build](#9c52cebc23c3dbbf) |  |  |
| [buildPlayerPoolV2](#475168822bb830c3) | arg0: java.util.concurrent.ConcurrentHashMap, arg1: java.lang.Integer |  |
| [build](#a889cbaa14c62164) |  |  |
| [invoke](#15843b83b9fdfe4e) |  |  |
| [invoke](#bd24192242e8f435) |  |  |
| [buildSourceMetadata](#32b0f4da375fa7c9) | arg0: com.linkedin.android.media.player.media.BaseVideoPlayMetadataMedia |  |
| [getOrCreateCollector](#0d714309612a5539) | arg0: androidx.media3.exoplayer.ExoPlayerImpl |  |
| [invoke](#d11a16297b6bb3c3) | arg0: java.lang.Object |  |
| [close](#3cab3998347f06ab) |  |  |
| [getResponseHeaders](#8d1cc4b28f2c579c) |  |  |
| [getUri](#ddbd5d2c3a1749c0) |  |  |
| [open](#57a11d2384221d98) | arg0: androidx.media3.datasource.DataSpec |  |
| [read](#c4aa63f5e08ee21c) | arg0: byte[], arg1: int, arg2: int |  |
| [createDataSource](#1e4ddb7311a894a0) |  |  |
| [<init>](#2e67a6392269b6a0) | arg0: com.google.protobuf.ByteString, arg1: com.linkedin.android.media.player.media.PlaybackModifier, arg2: com.linkedin.android.media.player.media.TrackingModifier, arg3: kotlin.jvm.functions.Function0 |  |
| [getMediaItem$media_player](#518d5e8766856573) |  |  |
| [<init>](#c40e16bd3089bc02) | arg0: com.linkedin.android.pegasus.merged.gen.videocontent.VideoPlayMetadata, arg1: int, arg2: java.lang.String, arg3: com.linkedin.android.media.player.tracking.MoatEventListener, arg4: boolean, arg5: boolean, arg6: boolean, arg7: int |  |
| [onLoadCompleted](#f46a28e97f0aed86) | arg0: int, arg1: androidx.media3.exoplayer.source.MediaSource$MediaPeriodId, arg2: androidx.media3.exoplayer.source.LoadEventInfo, arg3: androidx.media3.exoplayer.source.MediaLoadData |  |
| [reportNetworkLoad](#89ba398e6200f47c) | arg0: androidx.media3.exoplayer.source.LoadEventInfo, arg1: androidx.media3.exoplayer.source.MediaLoadData, arg2: com.linkedin.android.media.player.otel.MediaSpanOutcome, arg3: long |  |
| [createStreamingMediaSource](#32eae8d85a6a40f3) | arg0: androidx.media3.exoplayer.source.BaseMediaSource, arg1: androidx.media3.datasource.DataSource$Factory, arg2: androidx.media3.common.MediaItem |  |
| [fetchVideo$media_player](#c2c616a94322bc76) | arg0: java.lang.String, arg1: com.linkedin.android.media.player.media.PlaylistMediaFetcher$MediaFetchResultListener |  |
| [<init>](#9806431a47a801c1) | arg0: com.google.protobuf.ByteString |  |
| [<init>](#460c0c1100a025c9) |  |  |
| [prepareDownloadHelper](#59bbade530ff7e54) | arg0: long, arg1: io.opentelemetry.sdk.trace.AnchoredClock |  |
| [<init>](#e804b748692b9de7) | arg0: java.lang.String, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.media.player.media.MediaCache, arg4: com.linkedin.android.infra.sdui.actions.PrefetchScreensActionHandler$$ExternalSyntheticLambda1, arg5: android.content.Context, arg6: com.linkedin.android.tracking.sensor.MetricsSensor, arg7: java.util.concurrent.ConcurrentHashMap, arg8: java.util.concurrent.ExecutorService, arg9: com.linkedin.android.media.player.MediaPlayerConfig, arg10: com.linkedin.android.media.player.otel.MediaTracer |  |
| [onRealTimeResourceReceived](#1afcc6d893b3642f) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [handleCaptions](#9e8bdc0351e3bc4d) | arg0: java.util.List |  |
| [replaceSubtitleTrack](#0145f402fa2c053a) | arg0: java.lang.String, arg1: androidx.camera.core.ImageCapture$OutputFileResults |  |
| [setMedia](#e536a553ecbfdbf3) | arg0: java.lang.String, arg1: java.util.List, arg2: boolean | MEDIA_ASSET_STATUS |
| [<clinit>](#39ec7417633e3bc1) |  |  |
| [onTracksChanged](#be83c600e27bc7ed) | arg0: androidx.media3.common.Tracks |  |
| [<clinit>](#c14730e24626ad7e) |  |  |
| [onRenderedFirstFrame](#b9658b03b1d4850e) |  |  |
| [init](#f5d01154310c7bcd) | arg0: androidx.media3.extractor.ExtractorOutput |  |
| [<clinit>](#32b9656c2b737bae) |  |  |
| [hasSubtitleTrack](#e1f0fbdc5c6e0052) | arg0: java.util.ArrayList |  |
| [onClick](#885cfc93c232a3d3) | arg0: android.view.View |  |
| [onClick](#5bf90ab6088edd8b) | arg0: android.view.View |  |
| [invoke](#768b782942761359) |  | voyagerMessagingDashMessagingSettings.77c1d17e342fb83d63647c38c1764ffa |
| [<clinit>](#294d85e65271d8c1) |  |  |
| [mock](#e38271ddad1ce755) |  |  |

<a id="52d6a44fe4d7c82a"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/autoplay/AutoplayModifierKt$autoplay$1$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="bd083fa811b46c3d"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/AutoHideRunnable$$ExternalSyntheticLambda0;->run()V
```

Model declarations: `Lcom/linkedin/android/media/framework/overlays/TextOverlay;`, `Lcom/linkedin/android/messaging/conversationlist/ConversationListItemViewData;`, `Lcom/linkedin/android/messaging/messagelist/messagelistfooter/MessageListEditMessageFooterViewData;`, `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/messenger/data/model/MessageItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPill;`, `Lcom/linkedin/android/pegasus/gen/mediauploader/MediaUploadMetadata;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/CaptionFormat;`. See the model inventory for field types.

<a id="da782a5555be4e59"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/Media;-><clinit>()V
```


<a id="c90d0672f0807cdd"></a>

## provideDocumentLoader

DEX: `classes4.dex`. Return: `com.linkedin.android.documentviewer.core.DocumentLoader`.

```text
Lcom/linkedin/android/media/framework/MediaFrameworkApplicationModule;->provideDocumentLoader(Landroid/content/Context;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/litrackinglib/metric/Tracker;)Lcom/linkedin/android/documentviewer/core/DocumentLoader;
```


<a id="53106073cc6ea902"></a>

## provideMediaAssetManagersFactory

DEX: `classes4.dex`. Return: `com.linkedin.android.media.prefetching.MediaAssetManagersFactory`.

```text
Lcom/linkedin/android/media/framework/MediaFrameworkApplicationModule;->provideMediaAssetManagersFactory(Landroid/content/Context;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/media/player/media/MediaCache;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/media/player/media/PlaylistMediaFetcher;Ljava/util/concurrent/ExecutorService;Lcom/linkedin/android/media/player/PlaybackHistoryManager;Landroid/os/Handler;Lcom/linkedin/android/imageloader/interfaces/ImageLoader;Lcom/linkedin/android/image/loader/ImageLoader;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/media/player/otel/MediaTracer;)Lcom/linkedin/android/media/prefetching/MediaAssetManagersFactory;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/contentcreation/shared/MediaAssetStatus;`. See the model inventory for field types.

<a id="65aa37739a56eef9"></a>

## provideMediaIngester

DEX: `classes4.dex`. Return: `com.linkedin.android.media.ingester.MediaIngester`.

```text
Lcom/linkedin/android/media/framework/MediaFrameworkDataModule$Fakeable;->provideMediaIngester(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Ljava/util/concurrent/ThreadPoolExecutor;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/imageloader/interfaces/ImageLoader;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/media/ingester/MediaIngesterConfig;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/infra/lix/LixHelper;)Lcom/linkedin/android/media/ingester/MediaIngester;
```


<a id="10c79ca84620271d"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/framework/MediaUrnUtil$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Central routes: `DASH_MEDIA_TRANSCRIPTS`.

<a id="463467a086f7f915"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/VideoValidationUtils;-><clinit>()V
```


<a id="0851c0dab7581ba9"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/camera/CameraPreviewPresenter$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/MarketplacesReviewFormFeature;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/EntityLockupViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ExternalUrlPreview;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareMediaForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/sponsored/LeadGenFormContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/StandardizedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/CreateProposalResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenGatedContent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="2bde54e8e46b1445"></a>

## fetchAndParseCaptionsBlocking

DEX: `classes4.dex`. Return: `com.linkedin.android.architecture.data.Resource`.

```text
Lcom/linkedin/android/media/framework/captions/CaptionFileClientImpl;->fetchAndParseCaptionsBlocking(Landroid/net/Uri;Lcom/linkedin/android/pegasus/merged/gen/videocontent/CaptionFormat;)Lcom/linkedin/android/architecture/data/Resource;
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/videocontent/TranscriptLine$Builder;`. See the model inventory for field types.

<a id="fe3fd76c8376620d"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/imageviewer/SimpleImagePresenter;->onBind(Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/media/framework/imageviewer/SimpleImagePresenter;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;`. See the model inventory for field types.

<a id="48583d84cb1b2055"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/ingestion/MediaMultipartUploadFinalizerKt;-><clinit>()V
```

Central routes: `MEDIA_UPLOAD_METADATA_DASH`.

<a id="179e12690ee0b7fa"></a>

## subscribeToCvcUpdates

DEX: `classes4.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/media/framework/live/ConcurrentViewerCountManager;->subscribeToCvcUpdates(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Z)Landroidx/lifecycle/MutableLiveData;
```


<a id="db4d88523874f920"></a>

## subscribeRealtimeUpdate

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/live/cvc/ConcurrentViewerCountManager;->subscribeRealtimeUpdate()V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/visualmedia/realtime/RealtimeConcurrentViewerCount;`. See the model inventory for field types.

<a id="3bd3d23ffbfd6d25"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/picker/MediaPickerFragment;-><clinit>()V
```


<a id="90bbc1f5bf37a65b"></a>

## updateLocalTranscripts

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/repository/CaptionsRepositoryImpl;->updateLocalTranscripts(Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;Ljava/util/List;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="10124d9a8f798fad"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/repository/MediaStatusDashRepositoryImpl$getMediaAssetStatus$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;ILcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/media/framework/repository/MediaStatusDashRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="54b2aae4e004dc6e"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/media/framework/repository/MediaStatusDashRepositoryImpl$getMediaAssetStatus$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `MEDIA_ASSET_STATUS_DASH`.
Model declarations: `Lcom/linkedin/android/media/framework/repository/MediaStatusDashRepositoryImpl$getMediaAssetStatus$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaAssetStatus;`. See the model inventory for field types.

<a id="e45f37974122ab37"></a>

## observeMediaAssetStatus

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/repository/MediaStatusDashRepositoryImpl;->observeMediaAssetStatus(Lcom/linkedin/android/pegasus/gen/common/Urn;ILcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="f4197e0dd08b1896"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/ui/soundbutton/MediaVideoSoundUtil;-><init>(Landroid/content/Context;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;)V
```


<a id="2f8e2bc05765bf61"></a>

## getC2paUrlSpan

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.ui.spans.UrlSpan`.

```text
Lcom/linkedin/android/media/framework/util/C2PAToolTipUtils;->getC2paUrlSpan()Lcom/linkedin/android/infra/ui/spans/UrlSpan;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6282984`.

<a id="342cd3f254939e74"></a>

## getImageViewModelFromMedia

DEX: `classes4.dex`. Return: `com.linkedin.android.pegasus.dash.gen.voyager.dash.common.image.ImageViewModel`.

```text
Lcom/linkedin/android/media/framework/util/MediaUtil;->getImageViewModelFromMedia(Lcom/linkedin/android/media/framework/Media;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ScalingType;Ljava/lang/Double;)Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ImageUrl$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttribute$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttributeData$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttributeDataForWrite$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel$Builder;`. See the model inventory for field types.

<a id="413f8485da1e5c6c"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="ed5ac25381b28762"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/media/framework/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="786b4d256102ec19"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="df301bb094b20468"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/media/framework/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="66ec8160d61a62b9"></a>

## onResponse

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/virusscan/VirusScanService$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/media/framework/virusscan/VirusScanRequest;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaAssetScanStatus;`. See the model inventory for field types.

<a id="074fd2192d84a3c0"></a>

## checkVirusScanStatus

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/framework/virusscan/VirusScanService;->checkVirusScanStatus(Lcom/linkedin/android/media/framework/virusscan/VirusScanRequest;)V
```

Central routes: `MEDIA_ASSETS_SCAN_STATUS_DASH`.
Model declarations: `Lcom/linkedin/android/media/framework/virusscan/VirusScanRequest;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaAssetScanStatus;`. See the model inventory for field types.

<a id="dbd679113a34f32f"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/graphql/MediaGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerFeedDashOrganizationalPageUpdates.1d1fb616bb77ec0555550e4a42517425`, `voyagerFeedDashProfileContentViewModels.5cd79f01114a0cafbc583fc6c769e6b3`, `voyagerFeedDashUpdates.594fb42d7a2c0b0237397878761d9fe7`, `voyagerFeedDashVideoThemes.1ec106f1e3007bbd8a019c0e2bfda939`, `voyagerFeedDashVideoThemes.5d2ebc70c5db3b86ea387c5d404f530b`, `voyagerFeedDashVideoThemes.d4a6a524ec6ed488dc9abad4e719d1a5`, `voyagerFeedDashVideoUpdates.2bc33e3071603be8d936766a50e7f87b`, `voyagerFeedDashVideoUpdates.6328455c648f89912e0c4754a1c5cc3d`, `voyagerIdentityDashProfilePhotoGeneration.178e7ce780ce445f139c6cd4a706c6a4`, `voyagerVideoDashMediaAutogeneratedTranscripts.b4baffde43d8235cdc2d4e284de739e1`.

<a id="7e7f715950204661"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/graphql/MediaGraphQLClient;-><init>()V
```


<a id="1f66d14be3feddc9"></a>

## videoUpdatesV2

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/media/graphql/MediaGraphQLClient;->videoUpdatesV2(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoUseCase;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SortOrder;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/ThemedVideoFeedEntryPoint;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `videoUseCase` | `parameter:arg0` | Unknown |
| `entryPointUrn` | `register:v4` | Unknown |
| `entryActivityUrn` | `register:v5` | Unknown |
| `start` | `register:v6` | Unknown |
| `count` | `register:v7` | Unknown |
| `paginationToken` | `register:v8` | Unknown |
| `vieweeUrn` | `register:v9` | Unknown |
| `sortOrder` | `register:v10` | Unknown |
| `videoThemeUrn` | `register:v11` | Unknown |
| `feedEntryPoint` | `register:v12` | Unknown |

Persisted queries: `voyagerFeedDashVideoUpdates.2bc33e3071603be8d936766a50e7f87b`.
Response fields: `feedDashVideoUpdatesByVideoUseCaseV2`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoFeedMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="ce3fc76f57daf9c4"></a>

## validateImage$media_ingester

DEX: `classes4.dex`. Return: `com.linkedin.android.media.ingester.ValidationResult`.

```text
Lcom/linkedin/android/media/ingester/MediaValidator;->validateImage$media_ingester(Lcom/linkedin/gen/avro2pegasus/events/common/media/MediaContentCreationUseCase;Lcom/linkedin/android/media/ingester/metadata/ImageMetadata;)Lcom/linkedin/android/media/ingester/ValidationResult;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/mediaingestion/ImageSpec;`, `Lcom/linkedin/android/pegasus/gen/mediaingestion/MediaIngestionSpec;`, `Lcom/linkedin/android/pegasus/gen/mediaingestion/MediaSpec$Spec;`, `Lcom/linkedin/android/pegasus/gen/mediaingestion/MediaSpec;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/`.

<a id="e78c62b6ecc47d9c"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/dependency/DependencyFactory;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/media/ingester/MediaIngesterConfig;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/util/AdaptiveNetworkExecutor;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;Lcom/linkedin/android/documentviewer/compose/DocumentImageLoader;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/imageloader/interfaces/ImageLoader;Lcom/linkedin/android/tracking/sensor/MetricsSensor;)V
```


<a id="bc32e866c5d554e3"></a>

## extract

DEX: `classes4.dex`. Return: `com.linkedin.android.media.ingester.metadata.ImageMetadata`.

```text
Lcom/linkedin/android/media/ingester/metadata/ImageMetadataExtractor;->extract(Landroid/net/Uri;)Lcom/linkedin/android/media/ingester/metadata/ImageMetadata;
```


<a id="17d0bd0fdb33b491"></a>

## getTargetCompressionFormat

DEX: `classes4.dex`. Return: `android.graphics.Bitmap$CompressFormat`.

```text
Lcom/linkedin/android/media/ingester/preprocessing/ImagePreprocessor;->getTargetCompressionFormat(Ljava/lang/String;)Landroid/graphics/Bitmap$CompressFormat;
```


<a id="f4f2eac1ab962826"></a>

## shouldPreprocess

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/media/ingester/preprocessing/ImagePreprocessor;->shouldPreprocess(Landroid/net/Uri;Lcom/linkedin/android/media/ingester/metadata/ImageMetadata;Landroid/graphics/Bitmap;ILjava/util/List;F)Z
```


<a id="2285fc3001eeb827"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/preprocessing/ImagePreprocessorKt;-><clinit>()V
```


<a id="5bf4df60e75f2e9a"></a>

## getTargetVideoFormat

DEX: `classes4.dex`. Return: `android.media.MediaFormat`.

```text
Lcom/linkedin/android/media/ingester/preprocessing/VideoPreprocessor;->getTargetVideoFormat(Landroid/net/Uri;IILjava/util/List;Lcom/linkedin/android/media/ingester/Position;)Landroid/media/MediaFormat;
```


<a id="626d4d5a74491ff6"></a>

## hasUnsupportedTrackFormat

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/media/ingester/preprocessing/VideoPreprocessor;->hasUnsupportedTrackFormat(Landroid/net/Uri;I)Z
```


<a id="1251a8c4a3d087f9"></a>

## transformVideo

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/preprocessing/VideoPreprocessor;->transformVideo(Ljava/lang/String;Landroid/net/Uri;Ljava/lang/String;Landroid/media/MediaFormat;Landroid/net/Uri;Ljava/util/List;IZLcom/linkedin/android/media/ingester/Position;JJLcom/linkedin/android/litr/TransformationListener;)V
```


<a id="0c73c7ab8b7270c3"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/ingester/statemachine/MediaUploader$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `mediaUrn` | `toString(register:v11)` | Unknown |

Persisted queries: `voyagerVideoDashMediaAutogeneratedTranscripts.b4baffde43d8235cdc2d4e284de739e1`.
Response fields: `videoDashMediaAutogeneratedTranscriptsByAutogeneratedTranscripts`.
Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/RequestForProposalDeeplinkViewData;`, `Lcom/linkedin/android/media/pages/autocaptions/AutoCaptionsEditVideoViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaTranscript;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="542b99e019648737"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/tracking/TrackingUtil;-><init>(Ljava/lang/String;Lcom/linkedin/android/perf/commons/HurlStack;)V
```

Path/URL literals (presence does not prove endpoint use): `/li/track?nc=`.

<a id="3af01a6aa17f21e6"></a>

## completeLbpPurchase

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/tracking/TrackingUtil;->completeLbpPurchase(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;Lcom/android/billingclient/api/Purchase;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/guide/GuidePromptFetcherRepository$$ExternalSyntheticLambda0;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/payments-checkout-api/externalPayment?action=completeLbpPurchase`.

<a id="48f82a7d95245579"></a>

## completeSkuSwitch

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/tracking/TrackingUtil;->completeSkuSwitch(Lcom/linkedin/android/paymentslibrary/gpb/lbp/models/SwitchSkuRequest;Ljava/lang/String;Lcom/android/billingclient/api/Purchase;Lcom/linkedin/android/guide/GuidePromptFetcherRepository$$ExternalSyntheticLambda0;)V
```

Model declarations: `Lcom/linkedin/android/paymentslibrary/gpb/lbp/models/SwitchSkuRequest;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/payments-checkout-api/externalPayment?action=completeSkuSwitch`.

<a id="9aa68b51943d2f4c"></a>

## parseErrorResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/ingester/tracking/TrackingUtil;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="d73da40907723e1d"></a>

## parseSuccessResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/ingester/tracking/TrackingUtil;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="e92ce6c947544999"></a>

## prepareLbpPurchase

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/tracking/TrackingUtil;->prepareLbpPurchase(Ljava/lang/String;Lcom/linkedin/android/paymentslibrary/gpb/lbp/models/LbpGpbPurchaseRequest;Lcom/linkedin/android/paymentslibrary/gpb/lbp/LbpPreparePurchaseListener;)V
```

Model declarations: `Lcom/linkedin/android/paymentslibrary/gpb/lbp/models/LbpGpbPurchaseRequest;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/payments-checkout-api/externalPayment?action=prepareLbpPurchase`.

<a id="3351dcc4b934a73a"></a>

## prepareSkuSwitch

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/tracking/TrackingUtil;->prepareSkuSwitch(Lcom/linkedin/android/paymentslibrary/gpb/lbp/models/SwitchSkuRequest;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pem/PemTrackerImpl$$ExternalSyntheticLambda7;)V
```

Model declarations: `Lcom/linkedin/android/paymentslibrary/gpb/lbp/models/SwitchSkuRequest;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/payments-checkout-api/externalPayment?action=prepareSkuSwitch`.

<a id="71bb674177f9897c"></a>

## uploadTrackingEvent

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/media/ingester/tracking/TrackingUtil;->uploadTrackingEvent([BZ)Z
```


<a id="08eeb61e94d06c3b"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/util/MagicNumberUtil$MagicNumber;-><clinit>()V
```


<a id="5b00e31090405fd6"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/ingester/worker/UploadRegistrationWorker$executeIngestionPhase$6;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Central routes: `MEDIA_UPLOAD_METADATA_DASH`.
Model declarations: `Lcom/linkedin/android/media/ingester/request/UploadParams;`, `Lcom/linkedin/android/media/ingester/tracking/TrackingData;`, `Lcom/linkedin/android/media/ingester/worker/IngestionRequestData;`, `Lcom/linkedin/android/media/ingester/worker/UploadRegistrationWorker$RegistrationResult;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/mediauploader/MediaUploadMetadata;`. See the model inventory for field types.

<a id="c58f54c1b9e64ba7"></a>

## onCompleted

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester/worker/UploadWorker$submitUpload$2$1;->onCompleted(Ljava/util/List;)V
```

Model declarations: `Lcom/linkedin/android/media/ingester/worker/UploadWorker$submitUpload$2$1;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/mediauploader/CompleteMultipartUploadRequest$Builder;`, `Lcom/linkedin/android/pegasus/gen/mediauploader/MediaUploadMetadata;`. See the model inventory for field types.

<a id="d594b0ed7b306a29"></a>

## submitMultiPartFormDataUpload

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/ingester/worker/UploadWorker;->submitMultiPartFormDataUpload(Landroid/net/Uri;Lcom/linkedin/android/pegasus/gen/mediauploader/MediaUploadMetadata;Ljava/lang/String;Ljava/lang/String;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/mediauploader/MediaUploadMetadata;`. See the model inventory for field types.

<a id="cb6996bbbffe10bc"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester2/dependency/DependencyFactory;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/media/ingester2/MediaIngesterConfig;)V
```


<a id="da6a3e4792c31a9b"></a>

## extractMetadata

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/ingester2/metadata/ImageMetadataExtractor;->extractMetadata(Landroid/net/Uri;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="3802ff1b4bd9c7fa"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester2/preprocessing/ImagePreprocessor;-><init>(Landroid/content/Context;Lcom/squareup/tape2/QueueFile$Builder;Lcom/google/android/play/integrity/internal/ax;Lcom/linkedin/android/media/ingester2/util/LocalMediaUtil;Z)V
```


<a id="4c0b8f22b0533179"></a>

## getTargetCompressionFormat

DEX: `classes4.dex`. Return: `android.graphics.Bitmap$CompressFormat`.

```text
Lcom/linkedin/android/media/ingester2/preprocessing/ImagePreprocessor;->getTargetCompressionFormat(Ljava/lang/String;)Landroid/graphics/Bitmap$CompressFormat;
```


<a id="d058607a4c305dbb"></a>

## shouldPreprocess$media_ingester2

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/media/ingester2/preprocessing/ImagePreprocessor;->shouldPreprocess$media_ingester2(Landroid/net/Uri;Lcom/linkedin/android/media/ingester2/metadata/ImageMetadata;Landroid/graphics/Bitmap;Lcom/linkedin/android/media/ingester2/request/FrameTransformParams;Lcom/linkedin/android/media/ingester2/request/TargetFrameParams;)Z
```


<a id="25dbaf7f83b6649d"></a>

## validateImage$media_ingester2

DEX: `classes4.dex`. Return: `com.linkedin.android.media.ingester2.preprocessing.MediaValidator$ValidationResult`.

```text
Lcom/linkedin/android/media/ingester2/preprocessing/MediaValidator;->validateImage$media_ingester2(Lcom/linkedin/gen/avro2pegasus/events/common/media/MediaContentCreationUseCase;Lcom/linkedin/android/media/ingester2/metadata/ImageMetadata;)Lcom/linkedin/android/media/ingester2/preprocessing/MediaValidator$ValidationResult;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/mediaingestion/ImageSpec;`, `Lcom/linkedin/android/pegasus/gen/mediaingestion/MediaIngestionSpec;`, `Lcom/linkedin/android/pegasus/gen/mediaingestion/MediaSpec$Spec;`, `Lcom/linkedin/android/pegasus/gen/mediaingestion/MediaSpec;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/`.

<a id="3b96eed7b495d5cd"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester2/preprocessing/VideoPreprocessingSpec;-><init>(I)V
```


<a id="b0d6faf3bf63727c"></a>

## buildTrackTransforms$suspendImpl

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/ingester2/preprocessing/VideoPreprocessor;->buildTrackTransforms$suspendImpl(Lcom/linkedin/android/media/ingester2/preprocessing/VideoPreprocessor;Landroid/net/Uri;Lcom/linkedin/android/media/ingester2/request/PreprocessingParams;Landroid/media/MediaFormat;Ljava/lang/String;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="5d3c8662d0ae2c26"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/ingester2/util/MagicNumberUtil$MagicNumber;-><clinit>()V
```


<a id="665adeabe2e48349"></a>

## poll

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/ingester2/worker/PollingWorker;->poll(Ljava/lang/String;ILkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="e0445664ce005aa3"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/autocaptions/AutoCaptionsSettingsBottomSheetPresenter;->onBind(Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1327025`.

<a id="11a38172b54bdcae"></a>

## setTranscriptVisibility

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/autocaptions/edit/AutoCaptionsEditFeature;->setTranscriptVisibility(Z)V
```

Model declarations: `Lcom/linkedin/android/media/pages/autocaptions/AutoCaptionsEditVideoViewData;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="6a3bb4df0306e0c3"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/camera/CameraControlsPresenter$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```


<a id="f640411e475f6791"></a>

## startRecordingVideo

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/camera/CameraControlsPresenter;->startRecordingVideo()V
```


<a id="435a28c11f252c2c"></a>

## buildDescription

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/contentcredentials/ContentCredentialsBottomSheetPresenter;->buildDescription(Lcom/linkedin/android/media/framework/MediaType;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6282984`.

<a id="cc77d7ab909a6e3f"></a>

## onSettingSelected

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/dev/MediaDevSettingsFragment$5;->onSettingSelected(Lcom/linkedin/android/dev/settings/DevSettingsListFragment;)V
```

Path/URL literals (presence does not prove endpoint use): `https://example.com/manifest.m3u8`.

<a id="1933b9e40be4bcfa"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/document/detour/DocumentDetourClickListeners$3;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/97460`.

<a id="7816f96ea67e876c"></a>

## getSupportedMimeTypes

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/media/pages/document/detour/DocumentDetourManager;->getSupportedMimeTypes()Ljava/util/List;
```


<a id="1ba76aab350e2d8c"></a>

## onLoadWithArgument

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/media/pages/document/viewer/DocumentViewerFeature$2;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="2ad8e6004a4dd430"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/document/viewer/DocumentViewerPresenterV2;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/document/DocumentComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/sponsored/LeadGenFormContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenGatedContent;`, `Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;`. See the model inventory for field types.

<a id="ebb9423996533de1"></a>

## inflateContainer

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/imageedit/EnhanceImageInfoBottomSheetFragment;->inflateContainer(Landroid/view/View;Landroid/view/LayoutInflater;)V
```

Path/URL literals (presence does not prove endpoint use): `https://linkedin.com`.

<a id="5b74cb526440629b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/imageviewer/PhotoTagRepository$removeTag$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;ZLcom/linkedin/android/media/pages/imageviewer/PhotoTagRepository;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="fecda167467a56b6"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/media/pages/imageviewer/PhotoTagRepository$removeTag$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `CONTENT_CREATION_DASH`.
Model declarations: `Lcom/linkedin/android/media/pages/imageviewer/PhotoTagRepository$removeTag$1;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="99b3d574f477314c"></a>

## handleMediaIngestionJob

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/mediasharing/MediaDetourManager;->handleMediaIngestionJob(Ljava/util/ArrayList;Lcom/linkedin/android/media/pages/detour/DetourMediaState;Landroidx/lifecycle/MutableLiveData;Lcom/linkedin/android/media/ingester/job/IngestionJob;Lcom/linkedin/android/architecture/data/Status;Lcom/linkedin/android/pegasus/gen/common/Urn;Z)V
```

Model declarations: `Lcom/linkedin/android/media/ingester/job/IngestionTask;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/TapTargetForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareMediaCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareMediaForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/NativeMediaSource;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`. See the model inventory for field types.

<a id="56ccf13df53971ea"></a>

## onShareSuccess

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/media/pages/mediasharing/VideoDetourManager;->onShareSuccess(Lorg/json/JSONObject;Lcom/linkedin/android/litr/render/GlSingleFrameRenderer;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/ShareAudience;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`. See the model inventory for field types.

<a id="a8f54bfad5ee82e1"></a>

## getRequestForPage

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/media/pages/mediaviewer/MediaViewerVideoListRepository$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/media/pages/mediaviewer/MediaViewerVideoListRepository$$ExternalSyntheticLambda0;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoFeedMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="3a1f770a78e78f1e"></a>

## getVideoUpdateList

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/media/pages/mediaviewer/MediaViewerVideoListRepository;->getVideoUpdateList(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoUseCase;Lcom/linkedin/android/tracking/v2/event/PageInstance;Landroidx/lifecycle/LiveData;ZILcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SortOrder;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/ThemedVideoFeedEntryPoint;)Landroidx/lifecycle/LiveData;
```


<a id="53253a529ae4560f"></a>

## handleUntagResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/mediaviewer/TagBottomSheetFeature;->handleUntagResponse(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;ZLandroidx/lifecycle/MediatorLiveData;Lcom/linkedin/android/architecture/data/Resource;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="6a30c918f4f4fdde"></a>

## fetchVideoThemes

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/media/pages/mediaviewer/ThemeVideoUpdatesRepository;->fetchVideoThemes(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/ThemedVideoFeedEntryPoint;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="2ee9e82d4adf5cff"></a>

## getVideoThemes

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/media/pages/mediaviewer/ThemeVideoUpdatesRepository;->getVideoThemes(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/util/List;)Landroidx/lifecycle/LiveData;
```


<a id="29eb854234bc1a95"></a>

## fetchData

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerFeaturePlugin;->fetchData(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerDataSource;`, `Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerFeaturePlugin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="97f3baeb6fb3f0d4"></a>

## fetchFromDataManager

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerFeaturePlugin;->fetchFromDataManager(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerDataSource;`, `Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerFeaturePlugin;`. See the model inventory for field types.

<a id="3d97d8cf694d4386"></a>

## createCtaClickListenerFromNavigationContext

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.action.url.FeedUrlClickListener`.

```text
Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerViewPlugin;->createCtaClickListenerFromNavigationContext(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerViewData;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/navigation/FeedNavigationContext;)Lcom/linkedin/android/feed/framework/action/url/FeedUrlClickListener;
```

Model declarations: `Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerViewData;`. See the model inventory for field types.

<a id="fb84a39939020439"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/peek/ActorPeekBottomSheetFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/media/pages/peek/ActorPeekHeaderViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="533aa4d5ec826e81"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/peek/ActorPeekBottomSheetFeature$$ExternalSyntheticLambda4;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfilePremiumFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfilePremiumFeatureName;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/CustomAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organizationfeed/OrganizationalPageFeedFilterType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="c913c714e65fc469"></a>

## confirmEdits

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/media/pages/unifiedmediaeditor/preview/MediaEditorPreviewPresenter;->confirmEdits(Lcom/linkedin/android/media/framework/Media;Ljava/util/List;)Landroidx/lifecycle/LiveData;
```


<a id="5ed6ac12586622e2"></a>

## asPreviewMedia

DEX: `classes4.dex`. Return: `com.google.android.gms.internal.mlkit_vision_subject_segmentation.zzmj`.

```text
Lcom/linkedin/android/media/pages/unifiedmediaeditor/preview/PreviewMediaKt;->asPreviewMedia(Lcom/linkedin/android/media/framework/Media;Z)Lcom/google/android/gms/internal/mlkit_vision_subject_segmentation/zzmj;
```


<a id="4cfc999a569b27ba"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/util/OverlayUtil$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/notifications/optin/EdgeSettingsFragment;`, `Lcom/linkedin/android/pages/admin/feed/PagesActorSelectionFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/CardAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSettingOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/NotificationPill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProduct;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationCreationResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/growth/invitation/NormInvitation;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="eaec45e1db93e3de"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/pages/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="f91d006a36815dae"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/media/pages/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="1512599b1cd7ecc9"></a>

## internalGetViewDataBinding0$8

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/media/pages/view/DataBinderMapperImpl;->internalGetViewDataBinding0$8(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="14cc2bef20b5be89"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/player/DataSourceFactoryProvider$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="9c52cebc23c3dbbf"></a>

## build

DEX: `classes4.dex`. Return: `com.linkedin.android.media.player.simpleplayer.SimpleMediaPlayer`.

```text
Lcom/linkedin/android/media/player/MediaPlayerBuilder;->build()Lcom/linkedin/android/media/player/simpleplayer/SimpleMediaPlayer;
```


<a id="475168822bb830c3"></a>

## buildPlayerPoolV2

DEX: `classes4.dex`. Return: `com.linkedin.android.media.player.pool.MediaPlayerPoolImpl`.

```text
Lcom/linkedin/android/media/player/MediaPlayerPool;->buildPlayerPoolV2(Ljava/util/concurrent/ConcurrentHashMap;Ljava/lang/Integer;)Lcom/linkedin/android/media/player/pool/MediaPlayerPoolImpl;
```


<a id="a889cbaa14c62164"></a>

## build

DEX: `classes4.dex`. Return: `com.linkedin.android.media.player.simpleplayer.SimpleMediaPlayer`.

```text
Lcom/linkedin/android/media/player/PreloadAwarePlayerBuilder;->build()Lcom/linkedin/android/media/player/simpleplayer/SimpleMediaPlayer;
```


<a id="15843b83b9fdfe4e"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/player/PreloadAwarePlayerPool$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="bd24192242e8f435"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/player/PreloadAwarePlayerPoolV2$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="32b0f4da375fa7c9"></a>

## buildSourceMetadata

DEX: `classes4.dex`. Return: `com.bitmovin.analytics.api.SourceMetadata`.

```text
Lcom/linkedin/android/media/player/analytics/LiveVideoAnalyticsCollector;->buildSourceMetadata(Lcom/linkedin/android/media/player/media/BaseVideoPlayMetadataMedia;)Lcom/bitmovin/analytics/api/SourceMetadata;
```

Model declarations: `Lcom/linkedin/android/media/player/media/BaseVideoPlayMetadataMedia;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/AdaptiveStream;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/StreamingLocation;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://live\.licdn\.com/([^/]+)/([^/]+)/([^/]+)/.*`.

<a id="0d714309612a5539"></a>

## getOrCreateCollector

DEX: `classes4.dex`. Return: `com.bitmovin.analytics.media3.exoplayer.api.IMedia3ExoPlayerCollector`.

```text
Lcom/linkedin/android/media/player/analytics/LiveVideoAnalyticsCollector;->getOrCreateCollector(Landroidx/media3/exoplayer/ExoPlayerImpl;)Lcom/bitmovin/analytics/media3/exoplayer/api/IMedia3ExoPlayerCollector;
```

Path/URL literals (presence does not prove endpoint use): `https://analytics-ingress-global.bitmovin.com/`.

<a id="d11a16297b6bb3c3"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/player/composable/VideoKt$$ExternalSyntheticLambda4;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ImageReference;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PageMailboxBadge;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OwnerOrganizationUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PageMailbox;`. See the model inventory for field types.

<a id="3cab3998347f06ab"></a>

## close

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/ext/LiNetworkingHttpDataSource;->close()V
```


<a id="8d1cc4b28f2c579c"></a>

## getResponseHeaders

DEX: `classes4.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/media/player/ext/LiNetworkingHttpDataSource;->getResponseHeaders()Ljava/util/Map;
```


<a id="ddbd5d2c3a1749c0"></a>

## getUri

DEX: `classes4.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/media/player/ext/LiNetworkingHttpDataSource;->getUri()Landroid/net/Uri;
```


<a id="57a11d2384221d98"></a>

## open

DEX: `classes4.dex`. Return: `long`.

```text
Lcom/linkedin/android/media/player/ext/LiNetworkingHttpDataSource;->open(Landroidx/media3/datasource/DataSpec;)J
```


<a id="c4aa63f5e08ee21c"></a>

## read

DEX: `classes4.dex`. Return: `int`.

```text
Lcom/linkedin/android/media/player/ext/LiNetworkingHttpDataSource;->read([BII)I
```


<a id="1e4ddb7311a894a0"></a>

## createDataSource

DEX: `classes4.dex`. Return: `androidx.media3.datasource.DataSource`.

```text
Lcom/linkedin/android/media/player/ext/LiNetworkingHttpDataSourceFactory;->createDataSource()Landroidx/media3/datasource/DataSource;
```


<a id="2e67a6392269b6a0"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/media/BaseRenderPayloadVideo;-><init>(Lcom/google/protobuf/ByteString;Lcom/linkedin/android/media/player/media/PlaybackModifier;Lcom/linkedin/android/media/player/media/TrackingModifier;Lkotlin/jvm/functions/Function0;)V
```

Model declarations: `Lcom/linkedin/android/media/player/media/BaseRenderPayloadMedia;`, `Lproto/com/linkedin/digitalmedia/render/AdaptiveStreamType;`, `Lproto/com/linkedin/digitalmedia/render/TextTrackType;`. See the model inventory for field types.

<a id="518d5e8766856573"></a>

## getMediaItem$media_player

DEX: `classes4.dex`. Return: `androidx.media3.common.MediaItem`.

```text
Lcom/linkedin/android/media/player/media/BaseRenderPayloadVideo;->getMediaItem$media_player()Landroidx/media3/common/MediaItem;
```


<a id="c40e16bd3089bc02"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/media/BaseVideoPlayMetadataMedia;-><init>(Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;ILjava/lang/String;Lcom/linkedin/android/media/player/tracking/MoatEventListener;ZZZI)V
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/videocontent/AdaptiveStream;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/AdaptiveStreamProtocol;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/CaptionFormat;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/MediaSource;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/ProgressiveDownloadMetadata;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/StreamingLocation;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`, `Lpegasus/com/linkedin/android/pegasus/merged/gen/mediaInfra/C2paManifestData;`. See the model inventory for field types.

<a id="f46a28e97f0aed86"></a>

## onLoadCompleted

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/media/MediaItemMediaSourceEventListener;->onLoadCompleted(ILandroidx/media3/exoplayer/source/MediaSource$MediaPeriodId;Landroidx/media3/exoplayer/source/LoadEventInfo;Landroidx/media3/exoplayer/source/MediaLoadData;)V
```


<a id="89ba398e6200f47c"></a>

## reportNetworkLoad

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/media/MediaItemMediaSourceEventListener;->reportNetworkLoad(Landroidx/media3/exoplayer/source/LoadEventInfo;Landroidx/media3/exoplayer/source/MediaLoadData;Lcom/linkedin/android/media/player/otel/MediaSpanOutcome;J)V
```


<a id="32eae8d85a6a40f3"></a>

## createStreamingMediaSource

DEX: `classes4.dex`. Return: `androidx.media3.exoplayer.source.BaseMediaSource`.

```text
Lcom/linkedin/android/media/player/media/MediaItemMediaSourceFactory;->createStreamingMediaSource(Landroidx/media3/exoplayer/source/BaseMediaSource;Landroidx/media3/datasource/DataSource$Factory;Landroidx/media3/common/MediaItem;)Landroidx/media3/exoplayer/source/BaseMediaSource;
```


<a id="c2c616a94322bc76"></a>

## fetchVideo$media_player

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/media/PlaylistMediaFetcher;->fetchVideo$media_player(Ljava/lang/String;Lcom/linkedin/android/media/player/media/PlaylistMediaFetcher$MediaFetchResultListener;)V
```


<a id="9806431a47a801c1"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/media/RenderPayloadAudio;-><init>(Lcom/google/protobuf/ByteString;)V
```

Model declarations: `Lcom/linkedin/android/media/player/media/BaseRenderPayloadMedia;`. See the model inventory for field types.

<a id="460c0c1100a025c9"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/media/TrackingModifier;-><init>()V
```


<a id="59bbade530ff7e54"></a>

## prepareDownloadHelper

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/precaching/Prefetcher;->prepareDownloadHelper(JLio/opentelemetry/sdk/trace/AnchoredClock;)V
```


<a id="e804b748692b9de7"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/precaching/PrefetchingManager;-><init>(Ljava/lang/String;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/media/player/media/MediaCache;Lcom/linkedin/android/infra/sdui/actions/PrefetchScreensActionHandler$$ExternalSyntheticLambda1;Landroid/content/Context;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Ljava/util/concurrent/ConcurrentHashMap;Ljava/util/concurrent/ExecutorService;Lcom/linkedin/android/media/player/MediaPlayerConfig;Lcom/linkedin/android/media/player/otel/MediaTracer;)V
```


<a id="1afcc6d893b3642f"></a>

## onRealTimeResourceReceived

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/simpleplayer/AudioTrackManager$$ExternalSyntheticLambda0;->onRealTimeResourceReceived(Lcom/linkedin/android/architecture/data/Resource;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="9e8bdc0351e3bc4d"></a>

## handleCaptions

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/simpleplayer/SimpleMediaPlayer;->handleCaptions(Ljava/util/List;)V
```


<a id="0145f402fa2c053a"></a>

## replaceSubtitleTrack

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/media/player/simpleplayer/SimpleMediaPlayer;->replaceSubtitleTrack(Ljava/lang/String;Landroidx/camera/core/ImageCapture$OutputFileResults;)Z
```

Model declarations: `Lproto/com/linkedin/digitalmedia/render/TextTrackType;`. See the model inventory for field types.

<a id="e536a553ecbfdbf3"></a>

## setMedia

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/simpleplayer/SimpleMediaPlayer;->setMedia(Ljava/lang/String;Ljava/util/List;Z)V
```

Central routes: `MEDIA_ASSET_STATUS`.
Model declarations: `Lcom/linkedin/android/media/player/media/BaseVideoPlayMetadataMedia;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="39ec7417633e3bc1"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/simpleplayer/SubtitlesTrackManager;-><clinit>()V
```


<a id="be83c600e27bc7ed"></a>

## onTracksChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/simpleplayer/SubtitlesTrackManager;->onTracksChanged(Landroidx/media3/common/Tracks;)V
```


<a id="c14730e24626ad7e"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/simpleplayer/SubtitlesTrackManagerLegacy;-><clinit>()V
```


<a id="b9658b03b1d4850e"></a>

## onRenderedFirstFrame

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/simpleplayer/SubtitlesTrackManagerLegacy;->onRenderedFirstFrame()V
```


<a id="f5d01154310c7bcd"></a>

## init

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/subtitle/UnknownSubtitlesExtractor;->init(Landroidx/media3/extractor/ExtractorOutput;)V
```


<a id="32b9656c2b737bae"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/tracking/MediaPlaybackTrackingUtilKt;-><clinit>()V
```


<a id="e1f0fbdc5c6e0052"></a>

## hasSubtitleTrack

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/media/player/tracking/VideoRumTrackerV2;->hasSubtitleTrack(Ljava/util/ArrayList;)Z
```


<a id="885cfc93c232a3d3"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/ui/NextButton$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/interstitial/MediaSponsoredInterstitialClickListeners$createSkipListener$1;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/mypreferences/d/notification-categories/messaging`, `https://www.linkedin.com/help/linkedin/answer/97457`, `https://www.linkedin.com/help/linkedin/answer/a6282984`.

<a id="5bf90ab6088edd8b"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/ui/RestartButton$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/forms/FormSelectableOptionViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPageViewNextStepItemViewData;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewFeature;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/showcase/ServicesPagesShowcaseFormFeature;`, `Lcom/linkedin/android/media/pages/mediaviewer/survey/IvvPostLevelSurveyFeature;`, `Lcom/linkedin/android/messaging/connectionconversation/ConnectionConvTemplateItemViewData;`, `Lcom/linkedin/android/messaging/connectionconversation/MessagingConnectConversationFeature;`, `Lcom/linkedin/android/messaging/conversationlist/ConversationListItemViewData;`, `Lcom/linkedin/android/messaging/conversationlist/ConversationListSdkFeatureImpl;`, `Lcom/linkedin/android/messaging/generativemessagecompose/MessagingComposeGAIFeature;`, `Lcom/linkedin/android/messaging/generativemessagecompose/MessagingIntentViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/TapTarget;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/TapTargetAttributeType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/EntityLockupViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Position;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/StandardizedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/MarketplaceActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/PromoCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageViewSectionsHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGeneratedMessageIntent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGeneratedMessageIntentType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/TapTarget;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/TapTargetAttributeType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/services/page/`.

<a id="768b782942761359"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/media/player/ui/Scrubber$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Persisted queries: `voyagerMessagingDashMessagingSettings.77c1d17e342fb83d63647c38c1764ffa`.
Response fields: `messagingDashMessagingSettings`.
Model declarations: `Lcom/linkedin/android/messaging/conversationlist/presenter/ConversationListItemPresenter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingSettings;`. See the model inventory for field types.

<a id="294d85e65271d8c1"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/media/player/util/Av1PlaybackUtilKt;-><clinit>()V
```


<a id="e38271ddad1ce755"></a>

## mock

DEX: `classes3.dex`. Return: `com.linkedin.gen.avro2pegasus.events.EventHeader$Builder`.

```text
Lcom/linkedin/android/media/player/util/tracking/EventHeaderMock;->mock()Lcom/linkedin/gen/avro2pegasus/events/EventHeader$Builder;
```

Path/URL literals (presence does not prove endpoint use): `http://mock.tracking.server.linkedin.com`.
