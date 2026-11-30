# search: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onTextChanged](#5e12cd800114fcfb) | arg0: java.lang.CharSequence, arg1: int, arg2: int, arg3: int |  |
| [onViewCreated](#d738e3b0ae37f8b4) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<clinit>](#dbd4f1d57a8e3667) |  |  |
| [getDataBinder](#ba1effe4529fc05e) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#fd3523aa45ca2543) |  |  |
| [getDataBinder](#633c671b14ef00ff) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#4d522f65ff5e2df6) |  | voyagerNewsDashStorylines.b8fc87e4fa77a8c6ed874a631f01416e, voyagerRelationshipsDashMemberRelationships.08b9ab0a91c0dafcb65a2c0402d6a033, voyagerSearchDashClusters.c2c5d4b012c05a6a94396191208d45f6, voyagerSearchDashClusters.e024b649d5814853d96a99a16f3d7cbd, voyagerSearchDashCoachMentionsCluster.641ea69b9d2663803d69d1d43d655c75, voyagerSearchDashFilterClusters.d163cc1a7c36e8f4472c2b539b730829, voyagerSearchDashLazyLoadedActions.f7c157fea94443545b243516bd71affc, voyagerSearchDashRealtimeDecoration.5284f51dc534a251500d0fecc5b8bd52, voyagerSearchDashReusableClusteredTypeahead.6e7335760075be6a9bdeaf5959967b37, voyagerSearchDashReusableClusteredTypeahead.f7a1c854dcff3faab0f3acd0a13c5001, voyagerSearchDashReusableTypeahead.084eba793a2c9d482499a368edb60bcc, voyagerSearchDashReusableTypeahead.ae52ba922ef9ede5129d80936bd4249c, voyagerSearchDashReusableTypeahead.c162aca483265abbf2b7e777ef691f78, voyagerSearchDashReusableTypeahead.d46122f8b838c0f693a4151fee4183e3, voyagerSearchDashSearchAlert.91376b9feeb926d8ba91561b3d58353c, voyagerSearchDashSearchHome.30beb4736c8479e840bd511b7e4fc342, voyagerSearchDashTypeahead.0b3defba877012c806fcd8427c7ce135, voyagerSocialDashSocialDetails.6a3e4cffc9533cf974f128331d066042 |
| [<init>](#4b3417800a9d0f0b) |  |  |
| [searchClusterCollection](#538309abfb954bd6) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.SearchQueryForInput, arg1: java.lang.Integer, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.Integer | voyagerSearchDashClusters.c2c5d4b012c05a6a94396191208d45f6 |
| [searchGlobalTypeahead](#c156173a571ba733) | arg0: java.lang.String | voyagerSearchDashTypeahead.0b3defba877012c806fcd8427c7ce135 |
| [searchHome](#73c5e7fab6b055ca) |  | voyagerSearchDashSearchHome.30beb4736c8479e840bd511b7e4fc342 |
| [searchReusableTypeaheadByType](#35f5cea8b504f9b3) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadQueryForInput, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.TypeaheadType, arg3: java.lang.Integer | voyagerSearchDashReusableTypeahead.ae52ba922ef9ede5129d80936bd4249c |
| [access$createSearchRequest](#90009c6bf339be06) | arg0: com.linkedin.android.search.provider.SearchVideoUpdatesRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: int, arg3: com.linkedin.android.media.framework.mediaviewer.SearchVideoUpdateProviderData |  |
| [fetchLazyLoadedActions](#b25f2fe8b9c99445) | arg0: com.linkedin.android.search.reusablesearch.SearchResults |  |
| [fetchLazyLoadedSocialDetails](#5711fffd566ebce1) | arg0: com.linkedin.android.search.reusablesearch.SearchResults, arg1: com.linkedin.android.search.reusablesearch.SearchResultsArguments |  |
| [removeEntity](#f865898a9519f7fc) | arg0: com.linkedin.android.pegasus.gen.common.Urn |  |
| [setUpLazyLoadFiltersObserver](#60482062ce95bae1) | arg0: com.linkedin.android.search.reusablesearch.SearchResultsArguments, arg1: java.lang.String |  |
| [fireSearchOopsTrackingEvent](#18cfda1b3f73f61b) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: java.lang.Throwable |  |
| [fetchSearchResults](#c583a2bdcdb9093f) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.FlagshipSearchIntent, arg2: java.lang.String, arg3: java.util.Map, arg4: java.lang.String, arg5: com.linkedin.android.search.reusablesearch.SearchFrameworkFeatureImpl$$ExternalSyntheticLambda14, arg6: java.lang.String, arg7: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg8: boolean, arg9: java.util.ArrayList, arg10: boolean, arg11: java.lang.String, arg12: java.lang.String, arg13: java.lang.String, arg14: boolean, arg15: boolean, arg16: boolean, arg17: boolean, arg18: int, arg19: boolean |  |
| [getRequestForPage](#e06567127731b6e1) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [<init>](#968e1b2dbc183c2c) | arg0: com.linkedin.android.marketplaces.servicemarketplace.requestforproposal.RequestForProposalQuestionnaireRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: boolean, arg5: androidx.collection.ArrayMap, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#26717385e6fc01b7) | arg0: com.linkedin.android.marketplaces.servicemarketplace.servicespages.ServicesPagesFormRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: boolean, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#0f06f99da350428b) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.tetris.ProfilePromoTriggerAction, arg1: com.linkedin.android.profile.components.view.ProfileComponentRepositoryImpl, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: boolean, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#dfac59ad90fbec15) | arg0: com.linkedin.android.search.reusablesearch.SearchFrameworkRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.Object, arg3: boolean, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: int |  |
| [<init>](#620039b56b23ef91) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.JsonModel, arg2: com.linkedin.android.events.ProfessionalEventAttendeeRoleRepository, arg3: boolean, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#5e6136e3dce0cdea) |  | PROFESSIONAL_EVENTS_DASH, voyagerIdentityDashProfileCards.7c9a7a64b7a338415bf6d05ea8f358e7, voyagerMarketplacesDashServiceMarketplaceQuestionnaires.22134f5e1c589ce4f52bb4c67519218b, voyagerSearchDashFilterClusters.d163cc1a7c36e8f4472c2b539b730829, voyagerSearchDashLazyLoadedActions.f7c157fea94443545b243516bd71affc |
| [fetchSearchResults](#6f110951502d41bf) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.FlagshipSearchIntent, arg2: java.lang.String, arg3: java.util.Map, arg4: java.lang.String, arg5: androidx.arch.core.util.Function, arg6: java.lang.String, arg7: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg8: boolean, arg9: java.util.List, arg10: boolean, arg11: java.lang.String, arg12: java.lang.String, arg13: java.lang.String, arg14: boolean, arg15: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg16: boolean, arg17: java.lang.String, arg18: boolean, arg19: boolean, arg20: int, arg21: boolean, arg22: int |  |
| [fetchSearchResults](#37f0fe9ddc956847) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.FlagshipSearchIntent, arg2: java.util.Map, arg3: java.lang.String, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: java.util.ArrayList, arg6: boolean, arg7: boolean |  |
| [getCacheKey](#844cf6f183190f7e) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.FlagshipSearchIntent, arg1: java.lang.String, arg2: java.util.Map, arg3: java.lang.String, arg4: int, arg5: java.lang.String, arg6: java.lang.String, arg7: java.lang.String, arg8: java.lang.String, arg9: boolean, arg10: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.BserpPaginationContext |  |
| [onBind](#c3e7b86b09d401af) | arg0: com.linkedin.android.search.reusablesearch.entityresults.SearchEntityResultViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onClick](#1a604a13412ad250) | arg0: android.view.View | FEED |
| [onChanged](#8ba3df0d16e9cf17) | arg0: java.lang.Object |  |
| [onChanged$com$linkedin$android$search$serp$SearchResultsFragment$$ExternalSyntheticLambda14](#55b44b02efe6422a) | arg0: java.lang.Object | SEARCH_DASH_HISTORY |
| [onChanged](#95a74a3c65f474d7) | arg0: java.lang.Object |  |
| [handleSearchResults](#8a08fead6147cb70) | arg0: com.linkedin.android.architecture.data.Resource, arg1: com.linkedin.android.growth.registration.join.JoinBundle |  |
| [onClick](#68afd2b0bc82d84c) | arg0: android.view.View |  |
| [toggleSaveState](#6d67d4064f5b23ac) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SaveState, arg1: com.linkedin.android.tracking.v2.event.PageInstance | FEED_SAVE_STATES_DASH |
| [<init>](#37342a97283b4ff2) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: org.json.JSONObject, arg4: int |  |
| [<init>](#9bb7401353041c59) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: org.json.JSONObject, arg5: int |  |
| [<init>](#5f8aef85a1a4901a) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: org.json.JSONObject, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [<init>](#e50472a3e4060920) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#124112066f46fdbc) | arg0: java.lang.String, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: int |  |
| [<init>](#757839a597902429) | arg0: java.lang.String, arg1: org.json.JSONObject, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [getDataManagerRequest](#d997e63d44b7d10a) |  | COMPANY_DASH |
| [updateHistoryInCache](#5ac1b1159055fd6f) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.SearchSuggestionViewModel, arg1: int |  |
| [<init>](#2ba0954ba77e955f) | arg0: android.content.Context, arg1: com.linkedin.android.infra.data.CallTreeGenerator, arg2: com.linkedin.android.search.starter.home.SearchHomeRepositoryImpl, arg3: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg4: com.linkedin.android.search.starter.home.SearchHomeRecentEntitiesTransformer, arg5: com.linkedin.android.search.starter.home.SearchHomeQueriesTransformer, arg6: com.linkedin.android.search.starter.home.SearchHomeTitleItemTransformer, arg7: com.linkedin.consistency.ConsistencyManager, arg8: com.linkedin.android.rumclient.RUMClient, arg9: com.linkedin.android.search.starter.home.SearchHistoryItemsTransformer |  |
| [onViewCreated](#0d17ed1614803862) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [provideDebugData](#d40b55bebfb0b265) |  |  |
| [clearSearchHistory](#16c9a89185615668) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.datamanager.interfaces.RecordTemplateListener | SEARCH_DASH_HOME |
| [fetchSearchHome](#fb54ae152e2a2ba2) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [saveSearchHomeToCache](#988df8d84a13a849) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.search.SearchHome |  |
| [onResponse](#5b362fb980dc2eda) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [provideDebugData](#7a32199e99e281bb) |  |  |
| [provideSearchShortcut](#bc36e55804c0c30d) | arg0: android.content.Context, arg1: com.linkedin.android.home.HomeIntent, arg2: com.linkedin.android.infra.navigation.DeeplinkNavigationIntent, arg3: com.linkedin.android.infra.network.I18NManager, arg4: com.linkedin.android.infra.lix.LixHelper |  |
| [<clinit>](#818c3390a3cf33ad) |  |  |
| [getDataBinder](#6decbc01a9dbd26e) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [apply](#9093b8d438a34ef5) | arg0: java.lang.Object |  |
| [onClick](#1e33da1559c71dca) | arg0: android.content.DialogInterface, arg1: int | voyagerContentcreationDashShares.5ac0f705581f8b9527f322871a03ee3d, voyagerFeedDashPagesPostCollaborations.7016759cb45780057fa096312c14c01f |
| [onClick](#e23732f66c7886bb) | arg0: android.view.View |  |
| [updateCacheForDashJobActivityCard](#c3659fbb60caa052) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobActivityCard |  |

<a id="5e12cd800114fcfb"></a>

## onTextChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/ClearableEditText$2;->onTextChanged(Ljava/lang/CharSequence;III)V
```

Path/URL literals (presence does not prove endpoint use): `/help/linkedin/api/shake-for-feedback/fetchMatchedEmployees`.

<a id="d738e3b0ae37f8b4"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/coach/SearchMentionsFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="dbd4f1d57a8e3667"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/framework/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="ba1effe4529fc05e"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/search/framework/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="fd3523aa45ca2543"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/framework/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="633c671b14ef00ff"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/search/framework/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="4d522f65ff5e2df6"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/graphql/SearchGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerNewsDashStorylines.b8fc87e4fa77a8c6ed874a631f01416e`, `voyagerRelationshipsDashMemberRelationships.08b9ab0a91c0dafcb65a2c0402d6a033`, `voyagerSearchDashClusters.c2c5d4b012c05a6a94396191208d45f6`, `voyagerSearchDashClusters.e024b649d5814853d96a99a16f3d7cbd`, `voyagerSearchDashCoachMentionsCluster.641ea69b9d2663803d69d1d43d655c75`, `voyagerSearchDashFilterClusters.d163cc1a7c36e8f4472c2b539b730829`, `voyagerSearchDashLazyLoadedActions.f7c157fea94443545b243516bd71affc`, `voyagerSearchDashRealtimeDecoration.5284f51dc534a251500d0fecc5b8bd52`, `voyagerSearchDashReusableClusteredTypeahead.6e7335760075be6a9bdeaf5959967b37`, `voyagerSearchDashReusableClusteredTypeahead.f7a1c854dcff3faab0f3acd0a13c5001`, `voyagerSearchDashReusableTypeahead.084eba793a2c9d482499a368edb60bcc`, `voyagerSearchDashReusableTypeahead.ae52ba922ef9ede5129d80936bd4249c`, `voyagerSearchDashReusableTypeahead.c162aca483265abbf2b7e777ef691f78`, `voyagerSearchDashReusableTypeahead.d46122f8b838c0f693a4151fee4183e3`, `voyagerSearchDashSearchAlert.91376b9feeb926d8ba91561b3d58353c`, `voyagerSearchDashSearchHome.30beb4736c8479e840bd511b7e4fc342`, `voyagerSearchDashTypeahead.0b3defba877012c806fcd8427c7ce135`, `voyagerSocialDashSocialDetails.6a3e4cffc9533cf974f128331d066042`.

<a id="4b3417800a9d0f0b"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/graphql/SearchGraphQLClient;-><init>()V
```


<a id="538309abfb954bd6"></a>

## searchClusterCollection

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/search/graphql/SearchGraphQLClient;->searchClusterCollection(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchQueryForInput;Ljava/lang/Integer;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `query` | `parameter:arg0` | Unknown |
| `count` | `parameter:arg1` | Unknown |
| `origin` | `register:v5` | Unknown |
| `paginationToken` | `register:v6` | Unknown |
| `start` | `register:v7` | Unknown |

Persisted queries: `voyagerSearchDashClusters.c2c5d4b012c05a6a94396191208d45f6`.
Response fields: `searchDashClustersByAll`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c156173a571ba733"></a>

## searchGlobalTypeahead

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/search/graphql/SearchGraphQLClient;->searchGlobalTypeahead(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `query` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerSearchDashTypeahead.0b3defba877012c806fcd8427c7ce135`.
Response fields: `searchDashTypeaheadByGlobalTypeahead`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchSuggestionViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="73c5e7fab6b055ca"></a>

## searchHome

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/search/graphql/SearchGraphQLClient;->searchHome()Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Persisted queries: `voyagerSearchDashSearchHome.30beb4736c8479e840bd511b7e4fc342`.
Response fields: `searchDashSearchHome`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchHome;`. See the model inventory for field types.

<a id="35f5cea8b504f9b3"></a>

## searchReusableTypeaheadByType

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/search/graphql/SearchGraphQLClient;->searchReusableTypeaheadByType(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadQueryForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `keywords` | `parameter:arg0` | Unknown |
| `query` | `parameter:arg1` | Unknown |
| `type` | `parameter:arg2` | Unknown |
| `count` | `register:v6` | Unknown |

Persisted queries: `voyagerSearchDashReusableTypeahead.ae52ba922ef9ede5129d80936bd4249c`.
Response fields: `searchDashReusableTypeaheadByType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="90009c6bf339be06"></a>

## access$createSearchRequest

DEX: `classes6.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/search/provider/SearchVideoUpdatesRepository;->access$createSearchRequest(Lcom/linkedin/android/search/provider/SearchVideoUpdatesRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;ILcom/linkedin/android/media/framework/mediaviewer/SearchVideoUpdateProviderData;)Landroidx/lifecycle/MutableLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`. See the model inventory for field types.

<a id="b25f2fe8b9c99445"></a>

## fetchLazyLoadedActions

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkFeatureImpl;->fetchLazyLoadedActions(Lcom/linkedin/android/search/reusablesearch/SearchResults;)V
```


<a id="5711fffd566ebce1"></a>

## fetchLazyLoadedSocialDetails

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkFeatureImpl;->fetchLazyLoadedSocialDetails(Lcom/linkedin/android/search/reusablesearch/SearchResults;Lcom/linkedin/android/search/reusablesearch/SearchResultsArguments;)V
```


<a id="f865898a9519f7fc"></a>

## removeEntity

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkFeatureImpl;->removeEntity(Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`. See the model inventory for field types.

<a id="60482062ce95bae1"></a>

## setUpLazyLoadFiltersObserver

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkFeatureImpl;->setUpLazyLoadFiltersObserver(Lcom/linkedin/android/search/reusablesearch/SearchResultsArguments;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchQueryForInput$Builder;`, `Lcom/linkedin/android/search/reusablesearch/SearchResultsArguments;`. See the model inventory for field types.

<a id="18cfda1b3f73f61b"></a>

## fireSearchOopsTrackingEvent

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkPemHelper;->fireSearchOopsTrackingEvent(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/Throwable;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/restli/common/ErrorResponse;`. See the model inventory for field types.

<a id="c583a2bdcdb9093f"></a>

## fetchSearchResults

DEX: `classes6.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkPrefetchRepositoryImpl;->fetchSearchResults(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;Ljava/lang/String;Ljava/util/Map;Ljava/lang/String;Lcom/linkedin/android/search/reusablesearch/SearchFrameworkFeatureImpl$$ExternalSyntheticLambda14;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;ZLjava/util/ArrayList;ZLjava/lang/String;Ljava/lang/String;Ljava/lang/String;ZZZZIZ)Landroidx/lifecycle/MediatorLiveData;
```


<a id="e06567127731b6e1"></a>

## getRequestForPage

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterCollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl$$ExternalSyntheticLambda0;`. See the model inventory for field types.

<a id="968e1b2dbc183c2c"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/requestforproposal/RequestForProposalQuestionnaireRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;ZLandroidx/collection/ArrayMap;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="26717385e6fc01b7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl$1;-><init>(Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesFormRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;ZLcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="0f06f99da350428b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl$1;-><init>(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfilePromoTriggerAction;Lcom/linkedin/android/profile/components/view/ProfileComponentRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;ZLcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="dfac59ad90fbec15"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl$1;-><init>(Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/Object;ZLcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="620039b56b23ef91"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/events/ProfessionalEventAttendeeRoleRepository;ZLcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="5e6136e3dce0cdea"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `query` | `register:v6` | Unknown |
| `profileUrn` | `toString(register:v7)` | Unknown |
| `triggerAction` | `register:v6` | Unknown |
| `serviceSkill` | `register:v6` | Unknown |
| `excludeZipCodeQuestion` | `valueOf(register:v5)` | Unknown |
| `lazyLoadedActionsUrns` | `register:v6` | Unknown |

Central routes: `PROFESSIONAL_EVENTS_DASH`.
Persisted queries: `voyagerIdentityDashProfileCards.7c9a7a64b7a338415bf6d05ea8f358e7`, `voyagerMarketplacesDashServiceMarketplaceQuestionnaires.22134f5e1c589ce4f52bb4c67519218b`, `voyagerSearchDashFilterClusters.d163cc1a7c36e8f4472c2b539b730829`, `voyagerSearchDashLazyLoadedActions.f7c157fea94443545b243516bd71affc`.
Response fields: `identityDashProfileCardsByProfilePromo`, `marketplacesDashServiceMarketplaceQuestionnairesByServiceSkill`, `searchDashFilterClustersByFilters`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PromoCardCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfilePromoTriggerAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/ServiceMarketplaceQuestionnaireForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/LazyLoadedActions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchFilterCluster;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="6f110951502d41bf"></a>

## fetchSearchResults

DEX: `classes6.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl;->fetchSearchResults(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;Ljava/lang/String;Ljava/util/Map;Ljava/lang/String;Landroidx/arch/core/util/Function;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;ZLjava/util/List;ZLjava/lang/String;Ljava/lang/String;Ljava/lang/String;ZLcom/linkedin/android/datamanager/resources/DataManagerRequestType;ZLjava/lang/String;ZZIZI)Landroidx/lifecycle/MediatorLiveData;
```


<a id="37f0fe9ddc956847"></a>

## fetchSearchResults

DEX: `classes6.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkRepositoryImpl;->fetchSearchResults(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;Ljava/util/Map;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Ljava/util/ArrayList;ZZ)Landroidx/lifecycle/MediatorLiveData;
```


<a id="844cf6f183190f7e"></a>

## getCacheKey

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/search/reusablesearch/SearchFrameworkUtils;->getCacheKey(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;Ljava/lang/String;Ljava/util/Map;Ljava/lang/String;ILjava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;ZLcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/BserpPaginationContext;)Ljava/lang/String;
```


<a id="c3e7b86b09d401af"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/entityresults/SearchEntityResultContentBasePresenter;->onBind(Lcom/linkedin/android/search/reusablesearch/entityresults/SearchEntityResultViewData;Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityEmbeddedObject;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`. See the model inventory for field types.

<a id="1a604a13412ad250"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/entityresults/SearchEntityResultPresenterUtil$2;->onClick(Landroid/view/View;)V
```

Central routes: `FEED`.
Model declarations: `Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/AdServing;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TriggerAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/CompanyFollowingTrackingContextModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/FollowAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/genericnavigation/GenericNavigationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/InsertableVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LargeSingleVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LinkedInVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/navigation/FeedNavigationContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredMetadata;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="8ba3df0d16e9cf17"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/reusablesearch/filters/bottomsheet/SearchFiltersBottomSheetFeatureImpl$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="55b44b02efe6422a"></a>

## onChanged$com$linkedin$android$search$serp$SearchResultsFragment$$ExternalSyntheticLambda14

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/serp/SearchResultsFeature$$ExternalSyntheticLambda0;->onChanged$com$linkedin$android$search$serp$SearchResultsFragment$$ExternalSyntheticLambda14(Ljava/lang/Object;)V
```

Central routes: `SEARCH_DASH_HISTORY`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ArtDecoIconName;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/EntityLockupViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchSuggestionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchSuggestionViewModel$Builder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="95a74a3c65f474d7"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/serp/SearchResultsFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/EntityInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElement;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/DropdownItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/DropdownItemValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/Section;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/ShowPopoverAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/CelebrationTemplate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/Occasion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSettingOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfilePhotoFrame;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/InterviewPrepLearningContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/PremiumChooserFlow;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/profile/edit/nextbestaction/ProfileEditFormPageNextBestActionFeature;`, `Lcom/linkedin/android/profile/edit/nextbestaction/ProfileFormPageButtonViewData;`, `Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameEditFragmentViewData;`, `Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameEditOptionViewData;`. See the model inventory for field types.

<a id="8a08fead6147cb70"></a>

## handleSearchResults

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/serp/SearchResultsFragment;->handleSearchResults(Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/growth/registration/join/JoinBundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/restli/common/ErrorResponse;`. See the model inventory for field types.

<a id="68afd2b0bc82d84c"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/serp/SearchResultsSaveActionUtil$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/EmailDigestType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingSettings$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/search/serp/SearchResultsSaveActionViewData;`. See the model inventory for field types.

<a id="6d67d4064f5b23ac"></a>

## toggleSaveState

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/search/shared/SearchSharedFeature;->toggleSaveState(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Central routes: `FEED_SAVE_STATES_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`. See the model inventory for field types.

<a id="37342a97283b4ff2"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/shared/SearchSharedRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/json/JSONObject;I)V
```


<a id="9bb7401353041c59"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/shared/SearchSharedRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lorg/json/JSONObject;I)V
```


<a id="5f8aef85a1a4901a"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/shared/SearchSharedRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="e50472a3e4060920"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/shared/SearchSharedRepository$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="124112066f46fdbc"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/shared/SearchSharedRepository$1;-><init>(Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="757839a597902429"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/shared/SearchSharedRepository$1;-><init>(Ljava/lang/String;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="d997e63d44b7d10a"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/search/shared/SearchSharedRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `COMPANY_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="5ac1b1159055fd6f"></a>

## updateHistoryInCache

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/starter/SearchHistoryCacheFeature;->updateHistoryInCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchSuggestionViewModel;I)V
```


<a id="2ba0954ba77e955f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/starter/home/SearchHomeFeature;-><init>(Landroid/content/Context;Lcom/linkedin/android/infra/data/CallTreeGenerator;Lcom/linkedin/android/search/starter/home/SearchHomeRepositoryImpl;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/search/starter/home/SearchHomeRecentEntitiesTransformer;Lcom/linkedin/android/search/starter/home/SearchHomeQueriesTransformer;Lcom/linkedin/android/search/starter/home/SearchHomeTitleItemTransformer;Lcom/linkedin/consistency/ConsistencyManager;Lcom/linkedin/android/rumclient/RUMClient;Lcom/linkedin/android/search/starter/home/SearchHistoryItemsTransformer;)V
```


<a id="0d17ed1614803862"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/starter/home/SearchHomeFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="d40b55bebfb0b265"></a>

## provideDebugData

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/search/starter/home/SearchHomeFragment;->provideDebugData()Ljava/lang/String;
```


<a id="16c9a89185615668"></a>

## clearSearchHistory

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/starter/home/SearchHomeRepositoryImpl;->clearSearchHistory(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;)V
```

Central routes: `SEARCH_DASH_HOME`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="fb54ae152e2a2ba2"></a>

## fetchSearchHome

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/search/starter/home/SearchHomeRepositoryImpl;->fetchSearchHome(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Landroidx/lifecycle/LiveData;
```


<a id="988df8d84a13a849"></a>

## saveSearchHomeToCache

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/starter/home/SearchHomeRepositoryImpl;->saveSearchHomeToCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchHome;)V
```


<a id="5b362fb980dc2eda"></a>

## onResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/starter/home/SearchHomeViewModel$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="7a32199e99e281bb"></a>

## provideDebugData

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/search/starter/typeahead/SearchTypeaheadFragment;->provideDebugData()Ljava/lang/String;
```


<a id="bc36e55804c0c30d"></a>

## provideSearchShortcut

DEX: `classes4.dex`. Return: `android.content.pm.ShortcutInfo`.

```text
Lcom/linkedin/android/search/utils/SearchApplicationModule;->provideSearchShortcut(Landroid/content/Context;Lcom/linkedin/android/home/HomeIntent;Lcom/linkedin/android/infra/navigation/DeeplinkNavigationIntent;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/infra/lix/LixHelper;)Landroid/content/pm/ShortcutInfo;
```


<a id="818c3390a3cf33ad"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="6decbc01a9dbd26e"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/search/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="9093b8d438a34ef5"></a>

## apply

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/search/workflowtracker/SearchEntityJobPostingInsightTransformer;->apply(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingTrustClassification;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingTrustReview;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingTrustReviewStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityInsightUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`, `Lcom/linkedin/android/search/reusablesearch/entityresults/SearchEntityInsightsAggregateResponse;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/safety/notices?targetUrn=urn:li:jobPosting:`.

<a id="1e33da1559c71dca"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/workflowtracker/WorkflowTrackerCustomActionsHandler$1;->onClick(Landroid/content/DialogInterface;I)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `postCollaborationUrn` | `toString(register:v5)` | Unknown |
| `shareUrn` | `toString(new:Lcom/linkedin/android/semaphore/dialogs/SpinnerDialogFragment;)` | Unknown |

Persisted queries: `voyagerContentcreationDashShares.5ac0f705581f8b9527f322871a03ee3d`, `voyagerFeedDashPagesPostCollaborations.7016759cb45780057fa096312c14c01f`.
Response fields: `doRemoveMentionsContentcreationDashShares`, `doRemovePageAsCollaboratorFeedDashPagesPostCollaborations`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityActionDetails;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="e23732f66c7886bb"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/workflowtracker/WorkflowTrackerFragment$2;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/search/workflowtracker/WorkflowTrackerFragment;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/130322`, `https://www.linkedin.com/jobs/collections/recommended`.

<a id="c3659fbb60caa052"></a>

## updateCacheForDashJobActivityCard

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/search/workflowtracker/WorkflowTrackerRepository;->updateCacheForDashJobActivityCard(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobActivityCard;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobActivityCard;`. See the model inventory for field types.
