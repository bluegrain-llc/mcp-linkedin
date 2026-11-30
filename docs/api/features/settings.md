# settings: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onClick](#3cb3aa7add782d55) | arg0: android.content.DialogInterface, arg1: int |  |
| [onRefresh](#ab5fbc5014b15e12) |  |  |
| [onChanged](#a379fc8cbe6e9ec3) | arg0: java.lang.Object |  |
| [onCheckedChanged](#1ac23ef59ae4e2a3) | arg0: android.widget.CompoundButton, arg1: boolean |  |
| [onBind](#82bebb237e35b150) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onLoadWithArgument](#9493238f0ee5fcce) | arg0: java.lang.Object | SKILL_ASSESSMENT_QUESTION, voyagerJobsDashOnsiteApplyApplication.3a3ede1703d12540cf2e7e4bd04a3bbd |
| [<init>](#6b17227f8db41346) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: com.linkedin.android.settings.GlobalAlertsTransformer, arg2: com.linkedin.android.settings.GlobalAlertsRepository, arg3: com.linkedin.android.growth.directcomms.RecruiterCallsSettingsRepository, arg4: com.linkedin.android.settings.RecruiterCallsSettingsTransformer |  |
| [sendAction](#fbd7bc6b18597f8b) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String |  |
| [onClick](#3172908aa543bc9e) | arg0: android.view.View |  |
| [onBind](#ffc7122b5273111e) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [getSettingsRoute](#28238ef7b0d249ff) | arg0: com.linkedin.android.urls.SettingsUrlMapping$GlobalParams |  |
| [onClick](#4eb042609f671df6) | arg0: android.view.View |  |
| [onEvent](#b83e070c67e517d6) | arg0: java.lang.Object |  |
| [customRequestHeaderMap](#86ccc0df977c5585) |  |  |
| [isLinkedInUrl](#6dfd48bf11de2261) | arg0: java.lang.String |  |
| [shouldInterceptRequest](#4e32ab03024d9360) | arg0: android.webkit.WebView, arg1: android.webkit.WebResourceRequest |  |
| [showErrorView$1](#d1edc935a6e89e15) | arg0: boolean |  |
| [<clinit>](#1b65c52b0f094f19) |  |  |
| [getDataBinder](#611c78abbf6d202f) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="3cb3aa7add782d55"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/AppLanguageSettingsPresenter$2;->onClick(Landroid/content/DialogInterface;I)V
```


<a id="ab5fbc5014b15e12"></a>

## onRefresh

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/settings/AppLockFeature$1;->onRefresh()Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pages/admin/managefollowing/PagesAdminManageFollowingFeature;`, `Lcom/linkedin/android/pages/admin/managefollowing/tab/PagesAdminFollowingTabFeature;`, `Lcom/linkedin/android/pages/admin/restrictedmembers/PagesRestrictedEntityManagementFeature;`, `Lcom/linkedin/android/pages/member/events/PagesEventsViewAllFeature;`, `Lcom/linkedin/android/pages/member/productsmarketplace/OrganizationFeaturedContentSectionFeature;`, `Lcom/linkedin/android/pages/member/productsmarketplace/recommendations/ProductRecommendationFormFeature;`, `Lcom/linkedin/android/pages/workemail/WorkEmailFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/events/ProfessionalEventTimeBasedFilter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/pages/ViewContext;`. See the model inventory for field types.

<a id="a379fc8cbe6e9ec3"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/AppLockSettingsFragment$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttributeData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LinkedInVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityActionDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/KnowledgeCardV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/LazyLoadedActions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/NavigationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/ReportAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchAdditionalClusterTrackingParametersForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchAdditionalClusterUseCase;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchHome;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchItemUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/ShareViaLinkAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/ShareViaMessageAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/ShareViaPostAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredVideoBehavior;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`, `Lcom/linkedin/android/revenue/videocpc/SponsoredVideoViewerFragment;`, `Lcom/linkedin/android/search/reusablesearch/entityresults/SearchEntityResultInteractionData;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`. See the model inventory for field types.

<a id="1ac23ef59ae4e2a3"></a>

## onCheckedChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/AppLockSettingsPresenter$$ExternalSyntheticLambda0;->onCheckedChanged(Landroid/widget/CompoundButton;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PrivacySettings$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/selfid/SelfIdentificationSwitchControl$Builder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/profile/edit/selfid/SelfIdControlItemViewData;`. See the model inventory for field types.

<a id="82bebb237e35b150"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/AppLockSettingsPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/111422`.

<a id="9493238f0ee5fcce"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/settings/GlobalAlertFeatureImpl$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `jobPostingUrn` | `toString(register:v0)` | Unknown |

Central routes: `SKILL_ASSESSMENT_QUESTION`.
Persisted queries: `voyagerJobsDashOnsiteApplyApplication.3a3ede1703d12540cf2e7e4bd04a3bbd`.
Response fields: `jobsDashOnsiteApplyApplicationByJobPosting`.
Model declarations: `Lcom/linkedin/android/media/pages/mediaviewer/EntryPointUpdateFetchArgument;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/OnsiteApplyApplication;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/premium/analytics/RequestContext;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`, `Lcom/linkedin/android/sharing/pages/preview/SharePreviewUpdateArgument;`. See the model inventory for field types.

<a id="6b17227f8db41346"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/GlobalAlertFeatureImpl;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/settings/GlobalAlertsTransformer;Lcom/linkedin/android/settings/GlobalAlertsRepository;Lcom/linkedin/android/growth/directcomms/RecruiterCallsSettingsRepository;Lcom/linkedin/android/settings/RecruiterCallsSettingsTransformer;)V
```


<a id="fbd7bc6b18597f8b"></a>

## sendAction

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/settings/GlobalAlertFeatureImpl;->sendAction(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="3172908aa543bc9e"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/RecruiterCallsSettingsPresenter$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1728368`.

<a id="ffc7122b5273111e"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/RecruiterCallsSettingsPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1728368`.

<a id="28238ef7b0d249ff"></a>

## getSettingsRoute

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/settings/SettingsUrlMappingImpl;->getSettingsRoute(Lcom/linkedin/android/urls/SettingsUrlMapping$GlobalParams;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `/`, `/mypreferences/m/categories/accounts`, `https://www.linkedin.com`.

<a id="4eb042609f671df6"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/SettingsWebViewContainerFragment$2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/?trk=p_settings_helpcenter_globalnav_android`.

<a id="b83e070c67e517d6"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/settings/SettingsWebViewContainerFragment$8;->onEvent(Ljava/lang/Object;)Z
```


<a id="86ccc0df977c5585"></a>

## customRequestHeaderMap

DEX: `classes6.dex`. Return: `androidx.collection.ArrayMap`.

```text
Lcom/linkedin/android/settings/SettingsWebViewContainerFragment;->customRequestHeaderMap()Landroidx/collection/ArrayMap;
```


<a id="6dfd48bf11de2261"></a>

## isLinkedInUrl

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/settings/SettingsWebViewContainerFragment;->isLinkedInUrl(Ljava/lang/String;)Z
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="4e32ab03024d9360"></a>

## shouldInterceptRequest

DEX: `classes6.dex`. Return: `android.webkit.WebResourceResponse`.

```text
Lcom/linkedin/android/settings/SettingsWebViewContainerFragment;->shouldInterceptRequest(Landroid/webkit/WebView;Landroid/webkit/WebResourceRequest;)Landroid/webkit/WebResourceResponse;
```


<a id="d1edc935a6e89e15"></a>

## showErrorView$1

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/SettingsWebViewContainerFragment;->showErrorView$1(Z)V
```

Path/URL literals (presence does not prove endpoint use): `/accessibility`, `/legal/mobile/eula`, `/legal/privacy-policy`, `https://www.linkedin.com/help/linkedin/?trk=p_settings_helpcenter_globalnav_android`.

<a id="1b65c52b0f094f19"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/settings/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="611c78abbf6d202f"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/settings/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
