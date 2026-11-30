# datamanager: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onResponse](#a89b54d970cbd59a) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<init>](#c0cb850f937920f0) | arg0: androidx.collection.ArrayMap |  |
| [onRequestComplete](#f4c2ca7ab0662353) | arg0: java.util.Map, arg1: com.linkedin.android.datamanager.DataManagerException, arg2: int |  |
| [read](#37f2dabe886645dc) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder, arg2: java.lang.String |  |
| [delete](#21fd648c08081ffa) | arg0: java.lang.String |  |
| [read](#2197d4e42c24e3a5) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder, arg2: java.lang.String, arg3: boolean |  |
| [write](#8cb6385d987705e1) | arg0: java.lang.String, arg1: com.linkedin.data.lite.RecordTemplate |  |
| [writeImmediately](#aa1304d2d56fad6f) | arg0: com.linkedin.data.lite.RecordTemplate |  |
| [extractContentType](#ae7bee69226b29d9) | arg0: java.lang.String, arg1: boolean |  |
| [invokeSuspend](#ab4d0b1cd895430d) | arg0: java.lang.Object |  |
| [networkDataStoreRequest](#a375e55add4b35c1) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.datamanager.RequestConfig, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [networkRequest](#b8466f413729d6bd) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.datamanager.GraphQLRequestConfig, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [invoke](#aefb287ca6914996) |  |  |
| [<init>](#1912bac4c88eb391) | arg0: int |  |
| [invokeSuspend](#be479a9aa1e3fc29) | arg0: java.lang.Object |  |
| [invokeSuspend](#394eb438c0443f41) | arg0: java.lang.Object |  |
| [create](#ac08f69d46ba9db8) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#a375bfa58aa2eaba) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [create](#22c1028f02c7a73d) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#d127509096bc8bcf) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [create](#4a1407823473ff5d) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#cfae83b4e638d929) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#60eb6d2c37844953) | arg0: java.lang.Object |  |
| [create](#1bca5bf5e2874e56) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#46981e83a0e08367) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend$com$linkedin$android$infra$sdui$viewmodel$SduiPagedList$handleCacheFlow$cacheFlow$1](#ce48f16c7ee08e1f) | arg0: java.lang.Object |  |
| [invokeSuspend](#2f3e64aa710425fb) | arg0: java.lang.Object | voyagerLearningDashLearningVideos.2c68732b9844591a6d00e2d68ea2737e |
| [invoke](#4c2ab6a108a5fb29) | arg0: java.lang.Object |  |
| [onResponse](#283f7b90a6058f2c) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<clinit>](#d4a86a1dd23d188d) |  |  |
| [collectCacheSource](#2d01d4c5a743171d) | arg0: kotlin.jvm.functions.Function2, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [collectNetworkSource](#336c6bbeceac7343) | arg0: com.linkedin.android.architecture.data.Resource, arg1: kotlin.jvm.functions.Function2, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [collectSafely](#0dacee1d271aeca5) | arg0: kotlinx.coroutines.flow.internal.SafeCollector, arg1: kotlinx.coroutines.flow.AbstractFlow$collect$1 |  |
| [executeRequest](#101a24f9199be7f5) | arg0: com.linkedin.android.datamanager.DataRequest$Builder, arg1: int, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [invoke](#391203de78994103) | arg0: java.lang.Object |  |
| [collect](#8b2c30455153d7e5) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [dataFlow$default](#bf2f6e11c6702f4e) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.datamanager.RequestConfig, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: int |  |
| [dataFlow](#d7eed58082bdba7b) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.datamanager.RequestConfig, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: boolean |  |
| [dataStoreResponseFlow$default](#052811d7b1f63175) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.datamanager.GraphQLRequestConfig |  |
| [onResponse](#2de4fec2e9467a70) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [onResponse](#3649e17863265b47) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [cancel](#ee2b770bd6d21b52) |  |  |
| [<init>](#c9fc14e9ebdd4b16) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: int |  |
| [<init>](#46709dee199ba225) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.SocialDetail |  |
| [<init>](#0e4bf43740a534af) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: com.linkedin.android.datamanager.DataRequest$Builder |  |
| [<init>](#d67bb6477b91f299) | arg0: com.linkedin.android.growth.appactivation.SingularCampaignTrackingRepository, arg1: com.linkedin.android.datamanager.DataManager |  |
| [<init>](#63f64b572be771ed) | arg0: com.linkedin.android.growth.login.PushDeregisterRepository, arg1: com.linkedin.android.datamanager.DataManager |  |
| [<init>](#d23110fe622d8dc1) | arg0: com.linkedin.android.hiring.JobPostingRepository, arg1: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#46058cdcee300009) | arg0: com.linkedin.android.notifications.badger.BadgerRepository, arg1: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#1b38ac8561283eab) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg1: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#a39d3320b7c7f45a) | arg0: com.linkedin.android.trust.intervention.InterventionRepository, arg1: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#a17b78618a433944) | arg0: java.lang.Object, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: int |  |
| [getDataManagerRequest](#a3cc0f6dea8e747a) |  | COMPANY_DASH, PROFILE, PUSH_REGISTRATION, voyagerIdentityDashOpenToCards.3c6bebaf8879676cf1470ec4990b20ae, voyagerIdentityDashSelfIdentification.fc7795a63b1293e6bbc1a096b1a3bd5a, voyagerNotificationsDashBadgingItemCounts.81d96f91eeea995e1a65378cff471766, voyagerOnboardingDashSingularGeoFencing.a29982c7415274f58b0d170d7def99cc, voyagerTrustDashInterventionPage.3b0c7c6813e06079c8d5952acb469bf6 |
| [cancelLowerPrecedenceRequests](#131b59ee0696d925) | arg0: com.linkedin.android.datamanager.DataRequestWrapper |  |
| [poolRequest](#9c7a006a98f64ec7) | arg0: com.linkedin.android.datamanager.DataRequestWrapper, arg1: com.linkedin.android.datamanager.interfaces.RecordTemplateListener |  |
| [submit](#1b70e7008f952db7) | arg0: com.linkedin.android.datamanager.BaseAggregateRequestBuilder |  |
| [submitForConsistentLiveData](#e74a00ea1162ed6a) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder |  |
| [submitForPreGraphQLLiveData](#e9238ed2e69dee97) | arg0: com.linkedin.android.datamanager.DataRequest$Builder |  |
| [submitLocalRequest](#5f1d4e837f891173) | arg0: com.linkedin.android.datamanager.DataRequest, arg1: com.linkedin.android.datamanager.interfaces.RecordTemplateListener, arg2: com.linkedin.android.datamanager.interfaces.LocalDataStore |  |
| [submitNetworkRequest](#7cfd53aa4101f40e) | arg0: com.linkedin.android.datamanager.DataRequest, arg1: com.linkedin.android.datamanager.interfaces.RecordTemplateListener, arg2: com.linkedin.android.datamanager.interfaces.NetworkDataStore |  |
| [<clinit>](#ed18c79da707bbba) |  |  |
| [extractSymbolTable](#6c07fd07c349c60d) | arg0: java.lang.String |  |
| [addExtra](#c9fcaffb03255c05) | arg0: com.linkedin.android.datamanager.requestextra.RequestExtras$Key, arg1: java.lang.Object |  |
| [appendCustomHeaders](#5f1961dec125cd19) | arg0: java.util.Map |  |
| [build](#82f0aa8221df1f71) |  |  |
| [requestType](#b6b073315eba6fd4) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [<clinit>](#45283db4dd08b98b) |  |  |
| [<init>](#25bc846f0499e90f) | arg0: com.linkedin.android.datamanager.DataRequest$Builder |  |
| [cancel](#ba0daabc8333a6df) |  |  |
| [copyWithListener](#d15fb40431cee0f6) | arg0: com.linkedin.android.datamanager.interfaces.RecordTemplateListener |  |
| [delete](#f97d272214f54c08) |  |  |
| [get](#7ac51b63810ed932) |  |  |
| [post](#f11daa6581a7578f) |  |  |
| [put](#2978b3977771ad00) |  |  |
| [createSerializer](#6cc063a2ea04221c) | arg0: java.lang.String |  |
| [serializeToByteArray](#9483b344ec7b9706) | arg0: com.linkedin.data.lite.DataTemplate, arg1: java.lang.String |  |
| [serializeToString](#65c70ad933e3ac92) | arg0: com.linkedin.data.lite.RecordTemplate |  |
| [callListeners](#60691fbfe57d8c30) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [equals](#40341619abf03998) | arg0: java.lang.Object |  |
| [hashCode](#c998c68622778721) |  |  |
| [createParser](#93564205b8fe9dbc) | arg0: java.lang.String |  |
| [<init>](#5d5c6e62f10da0b2) |  |  |
| [<init>](#052bc640fea5dca4) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder, arg2: int |  |
| [<init>](#836c5bc5e22425de) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder, arg2: java.lang.String, arg3: java.lang.String, arg4: java.util.Map, arg5: java.lang.Integer, arg6: java.lang.Integer, arg7: int, arg8: boolean, arg9: com.linkedin.android.datamanager.requestextra.RequestExtras |  |
| [copy](#a46ff8bc166b4b69) | arg0: com.linkedin.data.lite.DataTemplateBuilder, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.requestextra.RequestExtras |  |
| [toDataRequestBuilder$data_manager_ArchitectureKtx](#ceb0dc8f389ad2ae) |  |  |
| [<init>](#19542c3883ac28f5) | arg0: com.linkedin.data.lite.DataTemplateBuilder, arg1: java.lang.String, arg2: java.lang.String, arg3: androidx.collection.ArrayMap, arg4: boolean, arg5: int |  |
| [<init>](#6aa2931c2f5d4144) | arg0: com.linkedin.data.lite.DataTemplateBuilder, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: java.util.Map, arg5: boolean, arg6: java.lang.Integer, arg7: java.lang.Integer, arg8: int, arg9: boolean, arg10: com.linkedin.android.datamanager.requestextra.RequestExtras |  |
| [copy](#5d96163e40c649ca) | arg0: com.linkedin.data.lite.DataTemplateBuilder, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.requestextra.RequestExtras |  |
| [toDataRequestBuilder$data_manager_ArchitectureKtx](#79dfee1b6d68011f) |  |  |
| [<init>](#bd06e1c80953d3c3) | arg0: com.linkedin.android.pegasus.gen.collection.CollectionTemplateBuilder |  |
| [build](#f7c284fa99049cef) |  |  |
| [asLiveDataFromGraphQL](#b2b206143fd07f63) | arg0: com.linkedin.android.datamanager.resources.DataManagerBackedResource |  |
| [<init>](#084ac813283daf0a) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: java.lang.String, arg2: androidx.collection.ArrayMap, arg3: int |  |
| [<init>](#5dfcce3aa780e472) | arg0: java.lang.String, arg1: androidx.collection.ArrayMap, arg2: kotlin.jvm.functions.Function0, arg3: int |  |
| [<init>](#374f5b4bfaba63fc) | arg0: kotlin.jvm.functions.Function0, arg1: java.lang.String, arg2: java.lang.String, arg3: java.util.Map, arg4: boolean, arg5: java.lang.Integer, arg6: java.lang.Integer, arg7: int, arg8: boolean, arg9: com.linkedin.android.datamanager.requestextra.RequestExtras |  |
| [copy](#e08598caa16520fa) | arg0: com.linkedin.data.lite.DataTemplateBuilder, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.requestextra.RequestExtras |  |
| [toDataRequestBuilder$data_manager_ArchitectureKtx](#30107040c8d0a7c8) |  |  |
| [onResponse](#fdc3f4ace4ddb76f) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<init>](#7150845d595ebc9c) | arg0: boolean, arg1: int |  |
| [build](#e44fe66e3c12784a) |  |  |
| [parallel](#7365ace05ca5e14a) |  |  |
| [copyWithCompletionCallback$1](#2c049a8489ed73e2) | arg0: com.linkedin.android.datamanager.AggregateCompletionCallback |  |
| [getAggregateError](#f7e8b1eb06d88e36) | arg0: java.util.Map |  |
| [onAggregateRequestFinished](#419827d511dc257a) | arg0: java.util.Map, arg1: int, arg2: com.linkedin.android.datamanager.AggregateRequestException |  |
| [submitSequentialMuxToNetwork](#9c09c48631db039a) | arg0: com.linkedin.android.datamanager.DataManager, arg1: int |  |
| [submitToCache](#a716c7c96927d389) | arg0: com.linkedin.android.datamanager.DataManager |  |
| [submitToNetwork](#829a0b52ada645dd) | arg0: com.linkedin.android.datamanager.DataManager |  |
| [<init>](#c2583edc67adfe54) | arg0: com.linkedin.android.pegasus.gen.common.JsonModel, arg1: java.lang.String, arg2: com.linkedin.data.lite.DataTemplateBuilder, arg3: java.lang.String, arg4: java.util.Map, arg5: int |  |
| [<init>](#a6890114884552ea) | arg0: com.linkedin.data.lite.RecordTemplate, arg1: java.lang.String, arg2: com.linkedin.data.lite.DataTemplateBuilder, arg3: java.lang.String, arg4: java.lang.String, arg5: java.util.Map, arg6: java.lang.Integer, arg7: java.lang.Integer, arg8: int, arg9: boolean, arg10: com.linkedin.android.datamanager.requestextra.RequestExtras, arg11: int |  |
| [copy](#9d33a8582d295a93) | arg0: com.linkedin.data.lite.DataTemplateBuilder, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.requestextra.RequestExtras |  |
| [toDataRequestBuilder$data_manager_ArchitectureKtx](#420e188c8311c325) |  |  |
| [<init>](#40a8f7eb56edbb7d) | arg0: int |  |
| [copy$default](#49ff5891b27b65f1) | arg0: com.linkedin.android.datamanager.RequestConfig, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.requestextra.RequestExtras |  |
| [setCommonProperties$data_manager_ArchitectureKtx](#42d15b39ac395dcc) | arg0: com.linkedin.android.datamanager.DataRequest$Builder |  |
| [<init>](#2647a60fcb78a350) | arg0: int |  |
| [didReceiveFirstChunk](#73e7d1a9fadf873a) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [dnsLookupDidEnd](#9598c833d97f1292) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [dnsLookupWillStart](#c9c08a6d4800d093) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [networkRequestDidEnd](#b6c4eb7655efc39a) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long, arg2: long, arg3: java.lang.String |  |
| [networkRequestEnqueued](#8cc0f81d111afcad) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey |  |
| [networkRequestWillStart](#bd7c82826105ff77) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [requestSendingDidEnd](#5fb4cbe7d2a1f08d) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [requestSendingWillStart](#0eebea1efa6dc37b) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [sslHandshakeDidEnd](#fd1fd74c4400f019) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [sslHandshakeWillStart](#b45aca967f67d0cd) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [tcpConnectionDidEnd](#36b0787b2f22fa66) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [tcpConnectionWillStart](#7be5af82f520dec8) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [<init>](#5a28a236c9997553) | arg0: int |  |
| [cancel](#2afea5279fa5eff7) |  |  |
| [networkRequestDidEnd](#97e2f5c06eb2ae53) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long, arg2: long, arg3: long, arg4: java.lang.String |  |
| [<init>](#1a94cf3000f5cca2) | arg0: int, arg1: java.util.Map, arg2: java.util.Map, arg3: java.lang.String, arg4: com.linkedin.android.networking.engines.cronet.MessageLoopResponseInputStream |  |
| [contentLength](#4d014c5cffbad49f) |  |  |
| [equals](#630ea42df50dcb6d) | arg0: java.lang.Object |  |
| [connectionDidTimeout](#6797c2dc009b6271) | arg0: long, arg1: java.lang.String |  |
| [didReceiveFirstChunk](#f4e315f7aa4ab794) | arg0: long, arg1: java.lang.String |  |
| [dnsLookupDidEnd](#080e6936ca9a0f40) | arg0: long, arg1: java.lang.String |  |
| [dnsLookupWillStart](#0571f093ccfa5516) | arg0: long, arg1: java.lang.String |  |
| [isSocketReused](#23b6c39ecfdbd26c) | arg0: java.lang.String, arg1: boolean |  |
| [requestCancelled](#735549b2ef827e51) | arg0: java.lang.String |  |
| [requestDidEnd](#778357926e50bc7d) | arg0: long, arg1: long, arg2: long, arg3: java.lang.String, arg4: java.lang.String |  |
| [requestDidEnd](#1d97abf538c7bb35) | arg0: long, arg1: long, arg2: java.lang.String, arg3: java.lang.String |  |
| [requestFailed](#5eb5c22ede34a999) | arg0: java.lang.String |  |
| [requestSendingDidEnd](#f75ff0418782458a) | arg0: long, arg1: java.lang.String |  |
| [requestSendingWillStart](#00c0bd3b6517999b) | arg0: long, arg1: java.lang.String |  |
| [requestSuccess](#e20fd1bb9b90b1c3) | arg0: java.lang.String |  |
| [requestTimedOut](#a07e78970b574ccf) | arg0: java.lang.String |  |
| [requestWillStart](#60a6f51c97aa24c2) | arg0: long, arg1: java.lang.String |  |
| [setCDNProvider](#f3bf91585a0354d5) | arg0: java.lang.String |  |
| [setFabricId](#85a8d33e4b966998) | arg0: java.lang.String |  |
| [setPopId](#a28629435501619d) | arg0: java.lang.String, arg1: java.lang.String |  |
| [setRequestType](#49946162e51c3e52) | arg0: int, arg1: java.lang.String |  |
| [setResponseHeaders](#1bbc38cb4f8530e0) | arg0: java.lang.String, arg1: java.util.Map |  |
| [sslHandshakeDidEnd](#5c868031482ff6b4) | arg0: long, arg1: java.lang.String |  |
| [sslHandshakeWillStart](#a17b10a92647e13f) | arg0: long, arg1: java.lang.String |  |
| [tcpConnectionDidEnd](#84ffb65114624e06) | arg0: long, arg1: java.lang.String |  |
| [tcpConnectionWillStart](#8e47748579b95dbb) | arg0: long, arg1: java.lang.String |  |
| [equals](#dc359c0fc550631e) | arg0: java.lang.Object |  |
| [<clinit>](#3a1b460f01f33599) |  |  |
| [<clinit>](#800846b3460f6202) |  |  |
| [onFirstActive](#5845f1e3265a5de8) |  |  |
| [$r8$lambda$0VVAD3Vx9Wpl4tTFEHq8woxlUUE](#6369650620cce5ab) | arg0: com.linkedin.android.datamanager.resources.DataManagerBackedResource, arg1: com.linkedin.android.infra.paging.PagingListGenerator$asLiveData$1, arg2: com.linkedin.android.architecture.data.Resource |  |
| [$r8$lambda$xijRrbtD1wVO_YUCMJ9odW-NtAo](#57fb71d6bd3254a7) | arg0: com.linkedin.android.datamanager.resources.DataManagerBackedResource, arg1: com.linkedin.android.datamanager.resources.DataManagerBackedResource$2, arg2: com.linkedin.android.architecture.data.Resource |  |
| [<init>](#47655a457df2b93c) | arg0: com.linkedin.android.datamanager.DataManager |  |
| [<init>](#ba4aa06019820031) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String |  |
| [<init>](#851c2e3b5b515625) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [asConsistentLiveData](#9edd1934ea7bc3e2) | arg0: com.linkedin.consistency.ConsistencyManager, arg1: com.linkedin.android.architecture.clearable.ClearableRegistry |  |
| [getCacheRequest](#1afc8dd0f892d408) |  |  |
| [loadFromNetwork](#b2a07a05f91ea9e2) | arg0: com.linkedin.android.datamanager.DataResponse |  |
| [values](#d9e6c75d08b5d0ef) |  |  |

<a id="a89b54d970cbd59a"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/AggregateRequest$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="c0cb850f937920f0"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/AggregateRequestException;-><init>(Landroidx/collection/ArrayMap;)V
```


<a id="f4c2ca7ab0662353"></a>

## onRequestComplete

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/AggregateRequestSubmitter$$ExternalSyntheticLambda0;->onRequestComplete(Ljava/util/Map;Lcom/linkedin/android/datamanager/DataManagerException;I)V
```


<a id="37f2dabe886645dc"></a>

## read

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/CacheRepository;->read(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="21fd648c08081ffa"></a>

## delete

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/CacheRepositoryImpl;->delete(Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="2197d4e42c24e3a5"></a>

## read

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/CacheRepositoryImpl;->read(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Z)Landroidx/lifecycle/LiveData;
```


<a id="8cb6385d987705e1"></a>

## write

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/CacheRepositoryImpl;->write(Ljava/lang/String;Lcom/linkedin/data/lite/RecordTemplate;)Landroidx/lifecycle/LiveData;
```


<a id="aa1304d2d56fad6f"></a>

## writeImmediately

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/CacheRepositoryImpl;->writeImmediately(Lcom/linkedin/data/lite/RecordTemplate;)Landroidx/lifecycle/LiveData;
```


<a id="ae7bee69226b29d9"></a>

## extractContentType

DEX: `classes3.dex`. Return: `int`.

```text
Lcom/linkedin/android/datamanager/ContentTypeProvider;->extractContentType(Ljava/lang/String;Z)I
```


<a id="ab4d0b1cd895430d"></a>

## invokeSuspend

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataCoroutineKt$networkRequest$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="a375e55add4b35c1"></a>

## networkDataStoreRequest

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataCoroutineKt;->networkDataStoreRequest(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/datamanager/RequestConfig;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="b8466f413729d6bd"></a>

## networkRequest

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataCoroutineKt;->networkRequest(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/datamanager/GraphQLRequestConfig;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="aefb287ca6914996"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/CommentsFeature$CommentsFetchArgument;`, `Lcom/linkedin/android/conversations/comments/InternalCommentsFetchArgument;`. See the model inventory for field types.

<a id="1912bac4c88eb391"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataFlow$Companion;-><init>(I)V
```


<a id="be479a9aa1e3fc29"></a>

## invokeSuspend

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectCacheSource$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="394eb438c0443f41"></a>

## invokeSuspend

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectNetworkSource$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="ac08f69d46ba9db8"></a>

## create

DEX: `classes3.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$2;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="a375bfa58aa2eaba"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="22c1028f02c7a73d"></a>

## create

DEX: `classes7.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4$1$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="d127509096bc8bcf"></a>

## invoke

DEX: `classes7.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4$1$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="4a1407823473ff5d"></a>

## create

DEX: `classes3.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="cfae83b4e638d929"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="60eb6d2c37844953"></a>

## invokeSuspend

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="1bca5bf5e2874e56"></a>

## create

DEX: `classes.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="46981e83a0e08367"></a>

## invoke

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="ce48f16c7ee08e1f"></a>

## invokeSuspend$com$linkedin$android$infra$sdui$viewmodel$SduiPagedList$handleCacheFlow$cacheFlow$1

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4;->invokeSuspend$com$linkedin$android$infra$sdui$viewmodel$SduiPagedList$handleCacheFlow$cacheFlow$1(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="2f3e64aa710425fb"></a>

## invokeSuspend

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$collectSafely$4;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `videoSlug` | `register:v2` | Unknown |

Persisted queries: `voyagerLearningDashLearningVideos.2c68732b9844591a6d00e2d68ea2737e`.
Response fields: `learningDashLearningVideosBySlug`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/sdui/viewdata/action/media/GetActiveMediaUploadsActionViewData;`. See the model inventory for field types.

<a id="4c2ab6a108a5fb29"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow$executeRequest$2$2;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="283f7b90a6058f2c"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataFlow$executeRequest$2$request$1;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="d4a86a1dd23d188d"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataFlow;-><clinit>()V
```


<a id="2d01d4c5a743171d"></a>

## collectCacheSource

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow;->collectCacheSource(Lkotlin/jvm/functions/Function2;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="336c6bbeceac7343"></a>

## collectNetworkSource

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow;->collectNetworkSource(Lcom/linkedin/android/architecture/data/Resource;Lkotlin/jvm/functions/Function2;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="0dacee1d271aeca5"></a>

## collectSafely

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow;->collectSafely(Lkotlinx/coroutines/flow/internal/SafeCollector;Lkotlinx/coroutines/flow/AbstractFlow$collect$1;)Ljava/lang/Object;
```


<a id="101a24f9199be7f5"></a>

## executeRequest

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlow;->executeRequest(Lcom/linkedin/android/datamanager/DataRequest$Builder;ILkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="391203de78994103"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlowBuildersKt$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/feed/interest/onboarding/InterestsOnboardingRecommendedActorViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InjectionHolder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorexperience/dashboard/JobSeekerPrefilledInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/EventsCardGroup;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingStep;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/detail/OnboardingStepDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/premium/analytics/view/FilterClusterViewData;`. See the model inventory for field types.

<a id="8b2c30455153d7e5"></a>

## collect

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/datamanager/DataFlowBuildersKt$dataFlow$$inlined$map$1;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="bf2f6e11c6702f4e"></a>

## dataFlow$default

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataFlowBuildersKt$dataFlow$$inlined$map$1`.

```text
Lcom/linkedin/android/datamanager/DataFlowBuildersKt;->dataFlow$default(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/datamanager/RequestConfig;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;I)Lcom/linkedin/android/datamanager/DataFlowBuildersKt$dataFlow$$inlined$map$1;
```


<a id="d7eed58082bdba7b"></a>

## dataFlow

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataFlowBuildersKt$dataFlow$$inlined$map$1`.

```text
Lcom/linkedin/android/datamanager/DataFlowBuildersKt;->dataFlow(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/datamanager/RequestConfig;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Z)Lcom/linkedin/android/datamanager/DataFlowBuildersKt$dataFlow$$inlined$map$1;
```


<a id="052811d7b1f63175"></a>

## dataStoreResponseFlow$default

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataFlow`.

```text
Lcom/linkedin/android/datamanager/DataFlowBuildersKt;->dataStoreResponseFlow$default(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/datamanager/GraphQLRequestConfig;)Lcom/linkedin/android/datamanager/DataFlow;
```


<a id="2de4fec2e9467a70"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="3649e17863265b47"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$$ExternalSyntheticLambda1;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="ee2b770bd6d21b52"></a>

## cancel

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$$ExternalSyntheticLambda4;->cancel()V
```


<a id="c9fc14e9ebdd4b16"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;I)V
```


<a id="46709dee199ba225"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;)V
```


<a id="0e4bf43740a534af"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/datamanager/DataRequest$Builder;)V
```


<a id="d67bb6477b91f299"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/growth/appactivation/SingularCampaignTrackingRepository;Lcom/linkedin/android/datamanager/DataManager;)V
```


<a id="63f64b572be771ed"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/growth/login/PushDeregisterRepository;Lcom/linkedin/android/datamanager/DataManager;)V
```


<a id="d23110fe622d8dc1"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/hiring/JobPostingRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="46058cdcee300009"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/notifications/badger/BadgerRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="1b38ac8561283eab"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="a39d3320b7c7f45a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Lcom/linkedin/android/trust/intervention/InterventionRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="a17b78618a433944"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;-><init>(Ljava/lang/Object;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;I)V
```


<a id="a3cc0f6dea8e747a"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/DataManager$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `COMPANY_DASH`, `PROFILE`, `PUSH_REGISTRATION`.
Persisted queries: `voyagerIdentityDashOpenToCards.3c6bebaf8879676cf1470ec4990b20ae`, `voyagerIdentityDashSelfIdentification.fc7795a63b1293e6bbc1a096b1a3bd5a`, `voyagerNotificationsDashBadgingItemCounts.81d96f91eeea995e1a65378cff471766`, `voyagerOnboardingDashSingularGeoFencing.a29982c7415274f58b0d170d7def99cc`, `voyagerTrustDashInterventionPage.3b0c7c6813e06079c8d5952acb469bf6`.
Response fields: `identityDashOpenToCardsByButton`, `identityDashSelfIdentification`, `notificationsDashBadgingItemCountsAll`, `onboardingDashSingularGeoFencing`, `trustDashInterventionPageByMember`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/SelfIdentificationForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/opento/OpenToCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/BadgingItemCount;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/appactivations/SingularGeoFencingInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/interventions/TrustInterventionPage;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/profile/VersionTag;`. See the model inventory for field types.

<a id="131b59ee0696d925"></a>

## cancelLowerPrecedenceRequests

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager;->cancelLowerPrecedenceRequests(Lcom/linkedin/android/datamanager/DataRequestWrapper;)V
```


<a id="9c7a006a98f64ec7"></a>

## poolRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequestWrapper`.

```text
Lcom/linkedin/android/datamanager/DataManager;->poolRequest(Lcom/linkedin/android/datamanager/DataRequestWrapper;Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;)Lcom/linkedin/android/datamanager/DataRequestWrapper;
```


<a id="1b70e7008f952db7"></a>

## submit

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager;->submit(Lcom/linkedin/android/datamanager/BaseAggregateRequestBuilder;)V
```


<a id="e74a00ea1162ed6a"></a>

## submitForConsistentLiveData

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/DataManager;->submitForConsistentLiveData(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;)Landroidx/lifecycle/LiveData;
```


<a id="e9238ed2e69dee97"></a>

## submitForPreGraphQLLiveData

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/DataManager;->submitForPreGraphQLLiveData(Lcom/linkedin/android/datamanager/DataRequest$Builder;)Landroidx/lifecycle/LiveData;
```


<a id="5f1d4e837f891173"></a>

## submitLocalRequest

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager;->submitLocalRequest(Lcom/linkedin/android/datamanager/DataRequest;Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;Lcom/linkedin/android/datamanager/interfaces/LocalDataStore;)V
```


<a id="7cfd53aa4101f40e"></a>

## submitNetworkRequest

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManager;->submitNetworkRequest(Lcom/linkedin/android/datamanager/DataRequest;Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;Lcom/linkedin/android/datamanager/interfaces/NetworkDataStore;)V
```


<a id="ed18c79da707bbba"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataManagerSymbolTableProvider;-><clinit>()V
```


<a id="6c07fd07c349c60d"></a>

## extractSymbolTable

DEX: `classes6.dex`. Return: `androidx.core.util.Pair`.

```text
Lcom/linkedin/android/datamanager/DataManagerSymbolTableProvider;->extractSymbolTable(Ljava/lang/String;)Landroidx/core/util/Pair;
```


<a id="c9fcaffb03255c05"></a>

## addExtra

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataRequest$Builder;->addExtra(Lcom/linkedin/android/datamanager/requestextra/RequestExtras$Key;Ljava/lang/Object;)V
```


<a id="5f1961dec125cd19"></a>

## appendCustomHeaders

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/DataRequest$Builder;->appendCustomHeaders(Ljava/util/Map;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="82f0aa8221df1f71"></a>

## build

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest`.

```text
Lcom/linkedin/android/datamanager/DataRequest$Builder;->build()Lcom/linkedin/android/datamanager/DataRequest;
```


<a id="b6b073315eba6fd4"></a>

## requestType

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/DataRequest$Builder;->requestType(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="45283db4dd08b98b"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataRequest$NetworkRetryHandler;-><clinit>()V
```


<a id="25bc846f0499e90f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataRequest;-><init>(Lcom/linkedin/android/datamanager/DataRequest$Builder;)V
```


<a id="ba0daabc8333a6df"></a>

## cancel

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataRequest;->cancel()V
```


<a id="d15fb40431cee0f6"></a>

## copyWithListener

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest`.

```text
Lcom/linkedin/android/datamanager/DataRequest;->copyWithListener(Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;)Lcom/linkedin/android/datamanager/DataRequest;
```


<a id="f97d272214f54c08"></a>

## delete

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/DataRequest;->delete()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="7ac51b63810ed932"></a>

## get

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/DataRequest;->get()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="f11daa6581a7578f"></a>

## post

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/DataRequest;->post()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="2978b3977771ad00"></a>

## put

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/DataRequest;->put()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="6cc063a2ea04221c"></a>

## createSerializer

DEX: `classes3.dex`. Return: `com.linkedin.data.lite.DataTemplateSerializer`.

```text
Lcom/linkedin/android/datamanager/DataRequestBodyFactory;->createSerializer(Ljava/lang/String;)Lcom/linkedin/data/lite/DataTemplateSerializer;
```


<a id="9483b344ec7b9706"></a>

## serializeToByteArray

DEX: `classes3.dex`. Return: `byte[]`.

```text
Lcom/linkedin/android/datamanager/DataRequestBodyFactory;->serializeToByteArray(Lcom/linkedin/data/lite/DataTemplate;Ljava/lang/String;)[B
```


<a id="65c70ad933e3ac92"></a>

## serializeToString

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/datamanager/DataRequestBodyFactory;->serializeToString(Lcom/linkedin/data/lite/RecordTemplate;)Ljava/lang/String;
```


<a id="60691fbfe57d8c30"></a>

## callListeners

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DataRequestWrapper;->callListeners(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="40341619abf03998"></a>

## equals

DEX: `classes3.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/datamanager/DataRequestWrapper;->equals(Ljava/lang/Object;)Z
```


<a id="c998c68622778721"></a>

## hashCode

DEX: `classes3.dex`. Return: `int`.

```text
Lcom/linkedin/android/datamanager/DataRequestWrapper;->hashCode()I
```


<a id="93564205b8fe9dbc"></a>

## createParser

DEX: `classes3.dex`. Return: `com.linkedin.data.lite.DataTemplateParser`.

```text
Lcom/linkedin/android/datamanager/DataResponseParserFactory;->createParser(Ljava/lang/String;)Lcom/linkedin/data/lite/DataTemplateParser;
```


<a id="5d5c6e62f10da0b2"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DeleteRequestConfig;-><init>()V
```


<a id="052bc640fea5dca4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DeleteRequestConfig;-><init>(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;I)V
```


<a id="836c5bc5e22425de"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/DeleteRequestConfig;-><init>(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Ljava/lang/String;Ljava/util/Map;Ljava/lang/Integer;Ljava/lang/Integer;IZLcom/linkedin/android/datamanager/requestextra/RequestExtras;)V
```


<a id="a46ff8bc166b4b69"></a>

## copy

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.RequestConfig`.

```text
Lcom/linkedin/android/datamanager/DeleteRequestConfig;->copy(Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Lcom/linkedin/android/datamanager/requestextra/RequestExtras;)Lcom/linkedin/android/datamanager/RequestConfig;
```


<a id="ceb0dc8f389ad2ae"></a>

## toDataRequestBuilder$data_manager_ArchitectureKtx

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/DeleteRequestConfig;->toDataRequestBuilder$data_manager_ArchitectureKtx()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="19542c3883ac28f5"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/GetRequestConfig;-><init>(Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Ljava/lang/String;Landroidx/collection/ArrayMap;ZI)V
```


<a id="6aa2931c2f5d4144"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/GetRequestConfig;-><init>(Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/util/Map;ZLjava/lang/Integer;Ljava/lang/Integer;IZLcom/linkedin/android/datamanager/requestextra/RequestExtras;)V
```


<a id="5d96163e40c649ca"></a>

## copy

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.RequestConfig`.

```text
Lcom/linkedin/android/datamanager/GetRequestConfig;->copy(Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Lcom/linkedin/android/datamanager/requestextra/RequestExtras;)Lcom/linkedin/android/datamanager/RequestConfig;
```


<a id="79dfee1b6d68011f"></a>

## toDataRequestBuilder$data_manager_ArchitectureKtx

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/GetRequestConfig;->toDataRequestBuilder$data_manager_ArchitectureKtx()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="bd06e1c80953d3c3"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/GetRequestConfigBuilder;-><init>(Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;)V
```


<a id="f7c284fa99049cef"></a>

## build

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.GetRequestConfig`.

```text
Lcom/linkedin/android/datamanager/GetRequestConfigBuilder;->build()Lcom/linkedin/android/datamanager/GetRequestConfig;
```

Model declarations: `Lcom/linkedin/android/datamanager/GetRequestConfigBuilder;`. See the model inventory for field types.

<a id="b2b206143fd07f63"></a>

## asLiveDataFromGraphQL

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/GraphQLExtensionsKt;->asLiveDataFromGraphQL(Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;)Landroidx/lifecycle/LiveData;
```


<a id="084ac813283daf0a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/GraphQLRequestConfig;-><init>(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Ljava/lang/String;Landroidx/collection/ArrayMap;I)V
```


<a id="5dfcce3aa780e472"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/GraphQLRequestConfig;-><init>(Ljava/lang/String;Landroidx/collection/ArrayMap;Lkotlin/jvm/functions/Function0;I)V
```


<a id="374f5b4bfaba63fc"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/GraphQLRequestConfig;-><init>(Lkotlin/jvm/functions/Function0;Ljava/lang/String;Ljava/lang/String;Ljava/util/Map;ZLjava/lang/Integer;Ljava/lang/Integer;IZLcom/linkedin/android/datamanager/requestextra/RequestExtras;)V
```


<a id="e08598caa16520fa"></a>

## copy

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.RequestConfig`.

```text
Lcom/linkedin/android/datamanager/GraphQLRequestConfig;->copy(Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Lcom/linkedin/android/datamanager/requestextra/RequestExtras;)Lcom/linkedin/android/datamanager/RequestConfig;
```


<a id="30107040c8d0a7c8"></a>

## toDataRequestBuilder$data_manager_ArchitectureKtx

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/GraphQLRequestConfig;->toDataRequestBuilder$data_manager_ArchitectureKtx()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="fdc3f4ace4ddb76f"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="7150845d595ebc9c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;-><init>(ZI)V
```


<a id="e44fe66e3c12784a"></a>

## build

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;->build()Lcom/linkedin/android/datamanager/MultiplexRequest;
```


<a id="7365ace05ca5e14a"></a>

## parallel

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;->parallel()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```


<a id="2c049a8489ed73e2"></a>

## copyWithCompletionCallback$1

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest;->copyWithCompletionCallback$1(Lcom/linkedin/android/datamanager/AggregateCompletionCallback;)Lcom/linkedin/android/datamanager/MultiplexRequest;
```


<a id="f7e8b1eb06d88e36"></a>

## getAggregateError

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.AggregateRequestException`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest;->getAggregateError(Ljava/util/Map;)Lcom/linkedin/android/datamanager/AggregateRequestException;
```


<a id="419827d511dc257a"></a>

## onAggregateRequestFinished

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest;->onAggregateRequestFinished(Ljava/util/Map;ILcom/linkedin/android/datamanager/AggregateRequestException;)V
```


<a id="9c09c48631db039a"></a>

## submitSequentialMuxToNetwork

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest;->submitSequentialMuxToNetwork(Lcom/linkedin/android/datamanager/DataManager;I)V
```


<a id="a716c7c96927d389"></a>

## submitToCache

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest;->submitToCache(Lcom/linkedin/android/datamanager/DataManager;)V
```


<a id="829a0b52ada645dd"></a>

## submitToNetwork

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/MultiplexRequest;->submitToNetwork(Lcom/linkedin/android/datamanager/DataManager;)V
```


<a id="c2583edc67adfe54"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/PutRequestConfig;-><init>(Lcom/linkedin/android/pegasus/gen/common/JsonModel;Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Ljava/util/Map;I)V
```


<a id="a6890114884552ea"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/PutRequestConfig;-><init>(Lcom/linkedin/data/lite/RecordTemplate;Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Ljava/lang/String;Ljava/util/Map;Ljava/lang/Integer;Ljava/lang/Integer;IZLcom/linkedin/android/datamanager/requestextra/RequestExtras;I)V
```


<a id="9d33a8582d295a93"></a>

## copy

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.RequestConfig`.

```text
Lcom/linkedin/android/datamanager/PutRequestConfig;->copy(Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Lcom/linkedin/android/datamanager/requestextra/RequestExtras;)Lcom/linkedin/android/datamanager/RequestConfig;
```


<a id="420e188c8311c325"></a>

## toDataRequestBuilder$data_manager_ArchitectureKtx

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/PutRequestConfig;->toDataRequestBuilder$data_manager_ArchitectureKtx()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="40a8f7eb56edbb7d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RequestConfig;-><init>(I)V
```


<a id="49ff5891b27b65f1"></a>

## copy$default

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.RequestConfig`.

```text
Lcom/linkedin/android/datamanager/RequestConfig;->copy$default(Lcom/linkedin/android/datamanager/RequestConfig;Ljava/lang/String;Lcom/linkedin/android/datamanager/requestextra/RequestExtras;)Lcom/linkedin/android/datamanager/RequestConfig;
```


<a id="42d15b39ac395dcc"></a>

## setCommonProperties$data_manager_ArchitectureKtx

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RequestConfig;->setCommonProperties$data_manager_ArchitectureKtx(Lcom/linkedin/android/datamanager/DataRequest$Builder;)V
```


<a id="2647a60fcb78a350"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RequestConfigBuilder;-><init>(I)V
```


<a id="73e7d1a9fadf873a"></a>

## didReceiveFirstChunk

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->didReceiveFirstChunk(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="9598c833d97f1292"></a>

## dnsLookupDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->dnsLookupDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="c9c08a6d4800d093"></a>

## dnsLookupWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->dnsLookupWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="b6c4eb7655efc39a"></a>

## networkRequestDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->networkRequestDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;JJLjava/lang/String;)V
```


<a id="8cc0f81d111afcad"></a>

## networkRequestEnqueued

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->networkRequestEnqueued(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;)V
```

Path/URL literals (presence does not prove endpoint use): `/voyager/api/`.

<a id="bd7c82826105ff77"></a>

## networkRequestWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->networkRequestWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="5fb4cbe7d2a1f08d"></a>

## requestSendingDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->requestSendingDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="0eebea1efa6dc37b"></a>

## requestSendingWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->requestSendingWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="fd1fd74c4400f019"></a>

## sslHandshakeDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->sslHandshakeDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="b45aca967f67d0cd"></a>

## sslHandshakeWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->sslHandshakeWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="36b0787b2f22fa66"></a>

## tcpConnectionDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->tcpConnectionDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="7be5af82f520dec8"></a>

## tcpConnectionWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$1;->tcpConnectionWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="5a28a236c9997553"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/RumOverlayDevSetting$RumSessionInfo;-><init>(I)V
```


<a id="2afea5279fa5eff7"></a>

## cancel

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/impl/LiNetworkDataStore$$ExternalSyntheticLambda0;->cancel()V
```


<a id="97e2f5c06eb2ae53"></a>

## networkRequestDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/interfaces/EventListener;->networkRequestDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;JJJLjava/lang/String;)V
```


<a id="1a94cf3000f5cca2"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/net/NetworkResponseListener$1;-><init>(ILjava/util/Map;Ljava/util/Map;Ljava/lang/String;Lcom/linkedin/android/networking/engines/cronet/MessageLoopResponseInputStream;)V
```


<a id="4d014c5cffbad49f"></a>

## contentLength

DEX: `classes5.dex`. Return: `long`.

```text
Lcom/linkedin/android/datamanager/net/NetworkResponseListener$1;->contentLength()J
```


<a id="630ea42df50dcb6d"></a>

## equals

DEX: `classes3.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/datamanager/perf/DataRequestKey;->equals(Ljava/lang/Object;)Z
```


<a id="6797c2dc009b6271"></a>

## connectionDidTimeout

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->connectionDidTimeout(JLjava/lang/String;)V
```


<a id="f4e315f7aa4ab794"></a>

## didReceiveFirstChunk

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->didReceiveFirstChunk(JLjava/lang/String;)V
```


<a id="080e6936ca9a0f40"></a>

## dnsLookupDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->dnsLookupDidEnd(JLjava/lang/String;)V
```


<a id="0571f093ccfa5516"></a>

## dnsLookupWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->dnsLookupWillStart(JLjava/lang/String;)V
```


<a id="23b6c39ecfdbd26c"></a>

## isSocketReused

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->isSocketReused(Ljava/lang/String;Z)V
```


<a id="735549b2ef827e51"></a>

## requestCancelled

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestCancelled(Ljava/lang/String;)V
```


<a id="778357926e50bc7d"></a>

## requestDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestDidEnd(JJJLjava/lang/String;Ljava/lang/String;)V
```


<a id="1d97abf538c7bb35"></a>

## requestDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestDidEnd(JJLjava/lang/String;Ljava/lang/String;)V
```


<a id="5eb5c22ede34a999"></a>

## requestFailed

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestFailed(Ljava/lang/String;)V
```


<a id="f75ff0418782458a"></a>

## requestSendingDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestSendingDidEnd(JLjava/lang/String;)V
```


<a id="00c0bd3b6517999b"></a>

## requestSendingWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestSendingWillStart(JLjava/lang/String;)V
```


<a id="e20fd1bb9b90b1c3"></a>

## requestSuccess

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestSuccess(Ljava/lang/String;)V
```


<a id="a07e78970b574ccf"></a>

## requestTimedOut

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestTimedOut(Ljava/lang/String;)V
```


<a id="60a6f51c97aa24c2"></a>

## requestWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->requestWillStart(JLjava/lang/String;)V
```


<a id="f3bf91585a0354d5"></a>

## setCDNProvider

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->setCDNProvider(Ljava/lang/String;)V
```


<a id="85a8d33e4b966998"></a>

## setFabricId

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->setFabricId(Ljava/lang/String;)V
```


<a id="a28629435501619d"></a>

## setPopId

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->setPopId(Ljava/lang/String;Ljava/lang/String;)V
```


<a id="49946162e51c3e52"></a>

## setRequestType

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->setRequestType(ILjava/lang/String;)V
```


<a id="1bbc38cb4f8530e0"></a>

## setResponseHeaders

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->setResponseHeaders(Ljava/lang/String;Ljava/util/Map;)V
```


<a id="5c868031482ff6b4"></a>

## sslHandshakeDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->sslHandshakeDidEnd(JLjava/lang/String;)V
```


<a id="a17b10a92647e13f"></a>

## sslHandshakeWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->sslHandshakeWillStart(JLjava/lang/String;)V
```


<a id="84ffb65114624e06"></a>

## tcpConnectionDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->tcpConnectionDidEnd(JLjava/lang/String;)V
```


<a id="8e47748579b95dbb"></a>

## tcpConnectionWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/perf/NetworkPerfEventListener;->tcpConnectionWillStart(JLjava/lang/String;)V
```


<a id="dc359c0fc550631e"></a>

## equals

DEX: `classes3.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/datamanager/perf/RumSessionUrlKey;->equals(Ljava/lang/Object;)Z
```


<a id="3a1b460f01f33599"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/requestextra/GraphQLRequestExtras;-><clinit>()V
```


<a id="800846b3460f6202"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/requestextra/PerfRequestExtras;-><clinit>()V
```


<a id="5845f1e3265a5de8"></a>

## onFirstActive

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource$2;->onFirstActive()V
```


<a id="6369650620cce5ab"></a>

## $r8$lambda$0VVAD3Vx9Wpl4tTFEHq8woxlUUE

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;->$r8$lambda$0VVAD3Vx9Wpl4tTFEHq8woxlUUE(Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;Lcom/linkedin/android/infra/paging/PagingListGenerator$asLiveData$1;Lcom/linkedin/android/architecture/data/Resource;)V
```


<a id="57fb71d6bd3254a7"></a>

## $r8$lambda$xijRrbtD1wVO_YUCMJ9odW-NtAo

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;->$r8$lambda$xijRrbtD1wVO_YUCMJ9odW-NtAo(Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource$2;Lcom/linkedin/android/architecture/data/Resource;)V
```


<a id="47655a457df2b93c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;-><init>(Lcom/linkedin/android/datamanager/DataManager;)V
```


<a id="ba4aa06019820031"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;)V
```


<a id="851c2e3b5b515625"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)V
```


<a id="9edd1934ea7bc3e2"></a>

## asConsistentLiveData

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;->asConsistentLiveData(Lcom/linkedin/consistency/ConsistencyManager;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```


<a id="1afc8dd0f892d408"></a>

## getCacheRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;->getCacheRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="b2a07a05f91ea9e2"></a>

## loadFromNetwork

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerBackedResource;->loadFromNetwork(Lcom/linkedin/android/datamanager/DataResponse;)V
```


<a id="d9e6c75d08b5d0ef"></a>

## values

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.resources.DataManagerRequestType[]`.

```text
Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;->values()[Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;
```
