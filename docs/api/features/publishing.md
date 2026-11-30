# publishing: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [devSettings](#2f5f6a45ba2ed861) | arg0: com.linkedin.android.infra.navigation.NavigationController |  |
| [neptunePublishingPulseDraft](#fdb747ad00edc419) | arg0: java.lang.String |  |
| [<clinit>](#b3a1a462981d93c6) |  | voyagerFeedDashInterestUpdates.4439574e8701d314dc7da0e9eda979b7, voyagerFeedDashSeriesUpdates.6e05be79cefb3c0e0d7a501caef16970, voyagerNewsDashRundowns.04ac07b93590739ff50941527766dc75, voyagerNewsDashRundowns.2a9454bd9fc252dd68499b06b79e0aa8, voyagerNewsDashStorylines.9ef935eca7cf1475c796b795b0c1cc0c, voyagerNewsDashStorylines.a3a2512dda5c0446e5332de73efad300, voyagerNewsDashStorylines.b6290b203dc4a2c93f52f29dfd06cec0, voyagerPublishingDashContentSeries.2d599d14f5b057abe7d0fac40540659e, voyagerPublishingDashFirstPartyArticles.4f7ebbb6d21b6d6622fd30a467e6d157, voyagerPublishingDashFirstPartyArticles.5ca1ba5b3c0da852e73e531a6032859c, voyagerPublishingDashFirstPartyArticles.8555e164956f2e55f80b69cc865cf34b, voyagerPublishingDashFirstPartyArticles.92d6a933d82b9942668672461f32f037, voyagerPublishingDashSeriesSubscribers.923bc9095c9f714880b8dd2e57861f5c |
| [<init>](#8ecc3d612910e28f) |  |  |
| [firstPartyArticlesByRelatedContent](#b38ffaba2dd347bb) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.publishing.ArticlesRelatedBy, arg2: java.lang.Integer | voyagerPublishingDashFirstPartyArticles.e698b79192bcec794d6f67b00f68d253 |
| [firstPartyArticlesByUrl](#39c049bc497d26de) | arg0: java.lang.String, arg1: java.lang.Long | voyagerPublishingDashFirstPartyArticles.53b8c86cfc5f67d84521f6fb3be49ea9 |
| [newsStorylinesTopStories](#55a3f1b700cae939) | arg0: java.lang.Integer, arg1: java.lang.Integer | voyagerNewsDashStorylines.9ef935eca7cf1475c796b795b0c1cc0c |
| [newsStorylinesTopStoriesLight](#7ec03a81b221bd8f) | arg0: java.lang.Integer, arg1: java.lang.Integer | voyagerNewsDashStorylines.b6290b203dc4a2c93f52f29dfd06cec0 |
| [newsStorylinesWithcontentTopic](#63489d710c95a229) | arg0: java.lang.String | voyagerNewsDashStorylines.a3a2512dda5c0446e5332de73efad300 |
| [newsletterBySeriesUrn](#f6c33c05a3bd1e96) | arg0: java.lang.String | voyagerPublishingDashContentSeries.2d599d14f5b057abe7d0fac40540659e |
| [<init>](#ce920081c83c1869) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: com.linkedin.android.architecture.clearable.ClearableRegistry, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchFirstPartyArticle](#93deb4e838ecd589) | arg0: com.linkedin.android.publishing.reader.ArticleReaderRepository$FirstPartyArticleArgs |  |
| [onLoadWithArgument](#a5cdde430ec9d9f7) | arg0: java.lang.Object |  |
| [onViewCreated](#df913f23c3ad0d35) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onBind](#995b3e237cd44a9e) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [invoke](#6ab78f4fbd3b7b43) | arg0: java.lang.Object |  |
| [getUpdateLiveDataFromUrns](#811c8533c03dbefa) | arg0: com.linkedin.android.publishing.reader.NativeArticleUpdateArgument, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [onViewCreated](#7ff2d276aae4dbc9) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [setErrorPage](#351b37847fe2c23a) | arg0: java.lang.Throwable |  |
| [onDialogItemClick](#2646327adc533a41) | arg0: int |  |
| [getLinkedInAiArticleUrlFromPermalink](#9c9f0d0121acc259) | arg0: java.lang.String, arg1: java.lang.String |  |
| [invoke](#f5b1aeaeb075682d) | arg0: java.lang.Object |  |
| [onClick](#d54ca566cd62006c) | arg0: android.view.View |  |
| [onBind](#65d602cc6efd18d2) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [getLinkedInArticleUrlFromPermalink](#c3da758b0e3f612c) | arg0: java.lang.String |  |
| [<clinit>](#6dd384ecd64994ba) |  |  |
| [setStory](#eef21ba207349e89) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.publishing.FirstPartyArticle, arg1: android.os.Handler |  |
| [getRequest](#85d411f57e51f187) | arg0: java.lang.String |  |
| [getDashUpdateGraphQLRequestBuilder$1](#81606963c54aecdc) | arg0: int, arg1: int | voyagerFeedDashSeriesUpdates.6e05be79cefb3c0e0d7a501caef16970 |
| [<clinit>](#841bad1e287845c0) |  |  |
| [getDataBinder](#2300d3d500c72991) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="2f5f6a45ba2ed861"></a>

## devSettings

DEX: `classes4.dex`. Return: `java.util.Set`.

```text
Lcom/linkedin/android/publishing/PublishingDevSettingsFragmentModule;->devSettings(Lcom/linkedin/android/infra/navigation/NavigationController;)Ljava/util/Set;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/advice/how-do-you-use-benchmarking-identify-implement-best-`.

<a id="fdb747ad00edc419"></a>

## neptunePublishingPulseDraft

DEX: `classes6.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/publishing/PublishingUrlMappingImpl;->neptunePublishingPulseDraft(Ljava/lang/String;)Landroid/content/Intent;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/pulse/draft/`.

<a id="b3a1a462981d93c6"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerFeedDashInterestUpdates.4439574e8701d314dc7da0e9eda979b7`, `voyagerFeedDashSeriesUpdates.6e05be79cefb3c0e0d7a501caef16970`, `voyagerNewsDashRundowns.04ac07b93590739ff50941527766dc75`, `voyagerNewsDashRundowns.2a9454bd9fc252dd68499b06b79e0aa8`, `voyagerNewsDashStorylines.9ef935eca7cf1475c796b795b0c1cc0c`, `voyagerNewsDashStorylines.a3a2512dda5c0446e5332de73efad300`, `voyagerNewsDashStorylines.b6290b203dc4a2c93f52f29dfd06cec0`, `voyagerPublishingDashContentSeries.2d599d14f5b057abe7d0fac40540659e`, `voyagerPublishingDashFirstPartyArticles.4f7ebbb6d21b6d6622fd30a467e6d157`, `voyagerPublishingDashFirstPartyArticles.5ca1ba5b3c0da852e73e531a6032859c`, `voyagerPublishingDashFirstPartyArticles.8555e164956f2e55f80b69cc865cf34b`, `voyagerPublishingDashFirstPartyArticles.92d6a933d82b9942668672461f32f037`, `voyagerPublishingDashSeriesSubscribers.923bc9095c9f714880b8dd2e57861f5c`.

<a id="8ecc3d612910e28f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;-><init>()V
```


<a id="b38ffaba2dd347bb"></a>

## firstPartyArticlesByRelatedContent

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;->firstPartyArticlesByRelatedContent(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/ArticlesRelatedBy;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `inputUrl` | `parameter:arg0` | Unknown |
| `relatedBy` | `parameter:arg1` | Unknown |
| `inputStart` | `valueOf(0)` | Unknown |
| `inputCount` | `parameter:arg2` | Unknown |

Persisted queries: `voyagerPublishingDashFirstPartyArticles.e698b79192bcec794d6f67b00f68d253`.
Response fields: `publishingDashFirstPartyArticlesByRelatedContent`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="39c049bc497d26de"></a>

## firstPartyArticlesByUrl

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;->firstPartyArticlesByUrl(Ljava/lang/String;Ljava/lang/Long;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `inputUrl` | `parameter:arg0` | Unknown |
| `creativeId` | `register:v6` | Unknown |
| `inputStart` | `register:v0` | Unknown |
| `inputCount` | `register:v1` | Unknown |

Persisted queries: `voyagerPublishingDashFirstPartyArticles.53b8c86cfc5f67d84521f6fb3be49ea9`.
Response fields: `publishingDashFirstPartyArticlesByUrl`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="55a3f1b700cae939"></a>

## newsStorylinesTopStories

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;->newsStorylinesTopStories(Ljava/lang/Integer;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `fetchProfiles` | `field:Ljava/lang/Boolean;->TRUE Ljava/lang/Boolean;` | Unknown |
| `count` | `register:v4` | Unknown |
| `start` | `register:v5` | Unknown |

Persisted queries: `voyagerNewsDashStorylines.9ef935eca7cf1475c796b795b0c1cc0c`.
Response fields: `newsDashStorylinesByTopStories`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Storyline;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="7ec03a81b221bd8f"></a>

## newsStorylinesTopStoriesLight

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;->newsStorylinesTopStoriesLight(Ljava/lang/Integer;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `count` | `register:v3` | Unknown |
| `start` | `register:v4` | Unknown |

Persisted queries: `voyagerNewsDashStorylines.b6290b203dc4a2c93f52f29dfd06cec0`.
Response fields: `newsDashStorylinesByPersonalizedStoriesLight`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Storyline;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="63489d710c95a229"></a>

## newsStorylinesWithcontentTopic

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;->newsStorylinesWithcontentTopic(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `contentTopicUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerNewsDashStorylines.a3a2512dda5c0446e5332de73efad300`.
Response fields: `newsDashStorylinesByContentTopic`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/news/Storyline;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="f6c33c05a3bd1e96"></a>

## newsletterBySeriesUrn

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;->newsletterBySeriesUrn(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `contentSeriesId` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerPublishingDashContentSeries.2d599d14f5b057abe7d0fac40540659e`.
Response fields: `publishingDashContentSeriesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/ContentSeries;`. See the model inventory for field types.

<a id="ce920081c83c1869"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/ArticleReaderRepository$FirstPartyArticleArgs;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="93deb4e838ecd589"></a>

## fetchFirstPartyArticle

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/publishing/reader/ArticleReaderRepositoryImpl;->fetchFirstPartyArticle(Lcom/linkedin/android/publishing/reader/ArticleReaderRepository$FirstPartyArticleArgs;)Landroidx/lifecycle/LiveData;
```


<a id="a5cdde430ec9d9f7"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/publishing/reader/NativeArticleReaderCarouselFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="df913f23c3ad0d35"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/NativeArticleReaderDashFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="995b3e237cd44a9e"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleReaderDynamicToastPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6245087`.

<a id="6ab78f4fbd3b7b43"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleReaderFeature$$ExternalSyntheticLambda3;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="811c8533c03dbefa"></a>

## getUpdateLiveDataFromUrns

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleReaderFeature;->getUpdateLiveDataFromUrns(Lcom/linkedin/android/publishing/reader/NativeArticleUpdateArgument;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/publishing/reader/NativeArticleUpdateArgument;`. See the model inventory for field types.

<a id="7ff2d276aae4dbc9"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleReaderFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/common/LocaleForInput$Builder;`. See the model inventory for field types.

<a id="351b37847fe2c23a"></a>

## setErrorPage

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleReaderFragment;->setErrorPage(Ljava/lang/Throwable;)V
```


<a id="2646327adc533a41"></a>

## onDialogItemClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleReaderLanguageSelectorBottomSheetFragment;->onDialogItemClick(I)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/merged/gen/common/Locale;`, `Lcom/linkedin/android/pegasus/merged/gen/common/LocaleForInput$Builder;`. See the model inventory for field types.

<a id="9c9f0d0121acc259"></a>

## getLinkedInAiArticleUrlFromPermalink

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleReaderUtils;->getLinkedInAiArticleUrlFromPermalink(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/advice/`.

<a id="f5b1aeaeb075682d"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/publishing/reader/aiarticle/bottomsheet/AiArticleBottomSheetContributionsSourceImpl$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/publishing/reader/aiarticle/bottomsheet/FetchSingleCommentArgs;`, `Lcom/linkedin/android/publishing/reader/aiarticle/bottomsheet/PagedContributionsArgs;`. See the model inventory for field types.

<a id="d54ca566cd62006c"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/listeners/PostSummaryAnalyticsClickListener;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/publishing/reader/listeners/PostSummaryAnalyticsClickListener;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/analytics/post-summary/%s`.

<a id="65d602cc6efd18d2"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/structured/ArticleReaderEmbedBlockPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/EmbedBlock;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="c3da758b0e3f612c"></a>

## getLinkedInArticleUrlFromPermalink

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/publishing/reader/utils/ArticleReaderUtils;->getLinkedInArticleUrlFromPermalink(Ljava/lang/String;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/pulse/`.

<a id="6dd384ecd64994ba"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/views/NativeArticleReaderContentView;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `http://lnkd.in/`.

<a id="eef21ba207349e89"></a>

## setStory

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/reader/views/NativeArticleReaderContentView;->setStory(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;Landroid/os/Handler;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/AuthorEntityUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/merged/gen/common/Locale;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://linkedin.com`.

<a id="85d411f57e51f187"></a>

## getRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/publishing/sdui/ContentSeriesSubscriptionStatusRefreshQueryProvider;->getRequest(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```


<a id="81606963c54aecdc"></a>

## getDashUpdateGraphQLRequestBuilder$1

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/publishing/series/newsletter/NewsletterHomeUpdatesFeature;->getDashUpdateGraphQLRequestBuilder$1(II)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `seriesUrn` | `register:v2` | Unknown |
| `start` | `valueOf(register:v7)` | Unknown |
| `count` | `valueOf(register:v8)` | Unknown |

Persisted queries: `voyagerFeedDashSeriesUpdates.6e05be79cefb3c0e0d7a501caef16970`.
Response fields: `feedDashSeriesUpdatesByContentSeriesUrn`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="841bad1e287845c0"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/publishing/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="2300d3d500c72991"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/publishing/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
