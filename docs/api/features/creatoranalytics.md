# creatoranalytics: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#aa70a7d69ac5d918) | arg0: com.linkedin.android.infra.screen.ScreenObserverRegistry, arg1: com.linkedin.android.infra.tracking.FragmentPageTracker, arg2: com.linkedin.android.infra.viewmodel.FragmentViewModelProvider, arg3: com.linkedin.android.infra.navigation.NavigationController, arg4: com.linkedin.android.infra.network.I18NManager, arg5: com.linkedin.android.litrackinglib.metric.Tracker, arg6: com.linkedin.android.infra.permissions.PermissionManager, arg7: com.linkedin.android.infra.di.util.Reference, arg8: com.linkedin.android.libra.helpers.LibraExportHelper |  |
| [onViewCreated](#62d2c4b2f3a7e718) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#70c592c1b23f3f7e) | arg0: com.linkedin.android.infra.screen.ScreenObserverRegistry, arg1: com.linkedin.android.infra.navigation.FragmentCreator, arg2: com.linkedin.android.infra.tracking.FragmentPageTracker, arg3: com.linkedin.android.infra.viewmodel.FragmentViewModelProvider, arg4: com.linkedin.android.infra.navigation.NavigationController, arg5: com.linkedin.android.infra.network.I18NManager, arg6: com.linkedin.android.infra.shared.MemberUtil, arg7: com.linkedin.android.litrackinglib.metric.Tracker, arg8: com.linkedin.android.infra.permissions.PermissionManager, arg9: com.linkedin.android.infra.di.util.Reference, arg10: com.linkedin.android.sharing.framework.ShareStatusViewManager, arg11: com.linkedin.android.libra.helpers.LibraExportHelper |  |
| [<init>](#75bf6c60147f9116) | arg0: com.linkedin.android.premium.analytics.card.AnalyticsCardFeature, arg1: com.linkedin.android.premium.analytics.export.AnalyticsExportFeature, arg2: com.linkedin.android.premium.analytics.viewstate.AnalyticsSavedStateManager, arg3: com.linkedin.android.premium.analytics.entitylist.AnalyticsEntityListFeature, arg4: com.linkedin.android.architecture.livedata.LiveDataCoordinator, arg5: com.linkedin.android.search.reusablesearch.SearchFrameworkFeature, arg6: com.linkedin.android.search.reusablesearch.SearchCustomTransformersProvider, arg7: java.util.Map, arg8: android.os.Bundle |  |
| [<clinit>](#3bbaab1ff09ad2ff) |  |  |

<a id="aa70a7d69ac5d918"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/creatoranalytics/CreatorAnalyticsLibraContainerFragment;-><init>(Lcom/linkedin/android/infra/screen/ScreenObserverRegistry;Lcom/linkedin/android/infra/tracking/FragmentPageTracker;Lcom/linkedin/android/infra/viewmodel/FragmentViewModelProvider;Lcom/linkedin/android/infra/navigation/NavigationController;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/permissions/PermissionManager;Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/libra/helpers/LibraExportHelper;)V
```


<a id="62d2c4b2f3a7e718"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/creatoranalytics/CreatorAnalyticsLibraContainerFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/creatoranalytics/CreatorAnalyticsLibraViewModel;`. See the model inventory for field types.

<a id="70c592c1b23f3f7e"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/creatoranalytics/CreatorAnalyticsLibraTabViewFragment;-><init>(Lcom/linkedin/android/infra/screen/ScreenObserverRegistry;Lcom/linkedin/android/infra/navigation/FragmentCreator;Lcom/linkedin/android/infra/tracking/FragmentPageTracker;Lcom/linkedin/android/infra/viewmodel/FragmentViewModelProvider;Lcom/linkedin/android/infra/navigation/NavigationController;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/permissions/PermissionManager;Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/sharing/framework/ShareStatusViewManager;Lcom/linkedin/android/libra/helpers/LibraExportHelper;)V
```


<a id="75bf6c60147f9116"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/creatoranalytics/CreatorAnalyticsViewModel;-><init>(Lcom/linkedin/android/premium/analytics/card/AnalyticsCardFeature;Lcom/linkedin/android/premium/analytics/export/AnalyticsExportFeature;Lcom/linkedin/android/premium/analytics/viewstate/AnalyticsSavedStateManager;Lcom/linkedin/android/premium/analytics/entitylist/AnalyticsEntityListFeature;Lcom/linkedin/android/architecture/livedata/LiveDataCoordinator;Lcom/linkedin/android/search/reusablesearch/SearchFrameworkFeature;Lcom/linkedin/android/search/reusablesearch/SearchCustomTransformersProvider;Ljava/util/Map;Landroid/os/Bundle;)V
```


<a id="3bbaab1ff09ad2ff"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/creatoranalytics/miniupdate/ContentAnalyticsMiniUpdateTransformationConfigFactory;-><clinit>()V
```
