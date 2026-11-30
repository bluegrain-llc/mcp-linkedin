# lcp: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onBind](#4f7e59a4a4176b4c) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onClick](#9969e2d53c64c519) | arg0: android.view.View |  |
| [onBind](#85ed1d8f33d27c33) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onClick](#0a0813fc4bf086a6) | arg0: android.view.View |  |
| [onMenuPopupClick](#5bf17df06edc11d2) | arg0: android.view.View, arg1: java.lang.Object, arg2: com.linkedin.android.infra.ui.popupmenu.MenuPopupActionModel |  |
| [<init>](#3268136bea790601) | arg0: com.linkedin.android.infra.screen.ScreenObserverRegistry, arg1: com.linkedin.android.infra.permissions.PermissionManager, arg2: com.linkedin.android.infra.webviewer.WebViewManager, arg3: com.linkedin.android.infra.navigation.NavigationController |  |
| [<clinit>](#0dcfa7b1d49e9cd7) |  |  |
| [getDataBinder](#30c74cf33cfe8a72) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="4f7e59a4a4176b4c"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/lcp/company/CareersCompanyLifeTabBrandingCardPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```


<a id="9969e2d53c64c519"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/lcp/company/CareersCompanyLifeTabSpotlightsItemPresenter$attachViewData$3;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/careers/company/CareersSpotlightItemViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/Video;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.vimeo.com/`, `https://www.youtube.com/watch?v=`.

<a id="85ed1d8f33d27c33"></a>

## onBind

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/lcp/company/CareersCompanyLifeTabSpotlightsItemPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```


<a id="0a0813fc4bf086a6"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/lcp/company/CareersContactCompanyPresenter$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/careers/company/CareersBrandingCardViewData;`, `Lcom/linkedin/android/careers/company/CareersCompanyParagraphViewData;`, `Lcom/linkedin/android/careers/company/CareersDropDownMenuCardViewData;`, `Lcom/linkedin/android/hiring/opento/ExistingJobPreviewPresenter;`, `Lcom/linkedin/android/hiring/opento/HiringPartnerSelectedChipViewData;`, `Lcom/linkedin/android/hiring/promote/JobPromotionBottomButtonCardViewData;`, `Lcom/linkedin/android/hiring/promote/JobPromotionBudgetCardViewData;`, `Lcom/linkedin/android/hiring/trust/VerifiedHiringV2ViewData;`, `Lcom/linkedin/android/landingpages/LandingPagesSectionViewData;`, `Lcom/linkedin/android/landingpages/LandingPagesTopCardViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextLink;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/NavigationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/content/YouTubeVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageVariablesTypeUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/Video;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/talentbrand/VideoSourceType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.vimeo.com/`, `https://www.youtube.com/watch?v=`.

<a id="5bf17df06edc11d2"></a>

## onMenuPopupClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/lcp/company/CompanyJobMenuOnClickListener;->onMenuPopupClick(Landroid/view/View;Ljava/lang/Object;Lcom/linkedin/android/infra/ui/popupmenu/MenuPopupActionModel;)V
```

Model declarations: `Lcom/linkedin/android/careers/company/CompanyJobItemViewData;`, `Lcom/linkedin/android/lcp/company/CompanyJobMenuOnClickListener;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/feedback/JobPostingRelevanceFeedbackChannel;`, `Lcom/linkedin/android/pegasus/gen/voyager/entities/shared/JobSavingInfo$Builder;`. See the model inventory for field types.

<a id="3268136bea790601"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/lcp/company/InterviewAiFragment;-><init>(Lcom/linkedin/android/infra/screen/ScreenObserverRegistry;Lcom/linkedin/android/infra/permissions/PermissionManager;Lcom/linkedin/android/infra/webviewer/WebViewManager;Lcom/linkedin/android/infra/navigation/NavigationController;)V
```

Path/URL literals (presence does not prove endpoint use): `https://`.

<a id="0dcfa7b1d49e9cd7"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/lcp/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="30c74cf33cfe8a72"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/lcp/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
