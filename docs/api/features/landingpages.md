# landingpages: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invoke](#00504f9249cac185) | arg0: java.lang.Object | voyagerOrganizationDashPageMailbox.98c1ab5e4325446d6c2251a7c1499499 |
| [apply](#8a24563f1576ab45) | arg0: com.linkedin.android.careers.company.CompanyMediaCardModel |  |
| [apply](#ee3e28062039ff62) | arg0: com.linkedin.android.landingpages.LandingPagesAggregateResponse |  |
| [<clinit>](#0854d9007366f144) |  | voyagerFeedDashLeadGenForm.11c2aa7d335f2d72cc144b11b5da4f8f, voyagerOrganizationDashCompanies.879f68513358de1bdff403b4ea20d1db, voyagerOrganizationDashLandingPageContents.cb5ff8c858b186df5ae7a1ce16ebe496 |
| [<init>](#61cd1646c0855fad) |  |  |
| [<clinit>](#80ae6750d30dc0fb) |  |  |
| [getDataBinder](#58e1458f9599dcd3) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="00504f9249cac185"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/landingpages/LandingPagesFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `count` | `valueOf(register:v8)` | Unknown |
| `start` | `valueOf(0)` | Unknown |

Persisted queries: `voyagerOrganizationDashPageMailbox.98c1ab5e4325446d6c2251a7c1499499`.
Response fields: `organizationDashPageMailboxByAdmin`.
Model declarations: `Lcom/linkedin/android/landingpages/LandingPagesAggregateResponse;`, `Lcom/linkedin/android/learning/LearningReviewCarouselViewData;`, `Lcom/linkedin/android/messaging/connectionconversation/ConnectionConvTemplateItemViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/PageMailbox;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageMediaModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageMediaTypeUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageVariablesTypeUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/TalentLeadsLandingPageVariables;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoTheme;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/TapTarget;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/TapTargetAttributeType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/m/organization/`.

<a id="8a24563f1576ab45"></a>

## apply

DEX: `classes3.dex`. Return: `com.linkedin.android.careers.company.CareersBrandingCardContainerViewData`.

```text
Lcom/linkedin/android/landingpages/LandingPagesMediaCardTransformer;->apply(Lcom/linkedin/android/careers/company/CompanyMediaCardModel;)Lcom/linkedin/android/careers/company/CareersBrandingCardContainerViewData;
```

Model declarations: `Lcom/linkedin/android/careers/company/CompanyMediaCardModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/content/YouTubeVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageMediaModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageMediaTypeUnion;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://i1.ytimg.com/vi/%s/maxresdefault.jpg`.

<a id="ee3e28062039ff62"></a>

## apply

DEX: `classes4.dex`. Return: `java.util.ArrayList`.

```text
Lcom/linkedin/android/landingpages/LandingPagesSectionTransformer;->apply(Lcom/linkedin/android/landingpages/LandingPagesAggregateResponse;)Ljava/util/ArrayList;
```

Model declarations: `Lcom/linkedin/android/landingpages/LandingPagesAggregateResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/content/YouTubeVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageMediaModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageMediaTypeUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageSectionUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageTextModule;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://i1.ytimg.com/vi/%s/maxresdefault.jpg`.

<a id="0854d9007366f144"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/landingpages/graphql/LandingPagesGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerFeedDashLeadGenForm.11c2aa7d335f2d72cc144b11b5da4f8f`, `voyagerOrganizationDashCompanies.879f68513358de1bdff403b4ea20d1db`, `voyagerOrganizationDashLandingPageContents.cb5ff8c858b186df5ae7a1ce16ebe496`.

<a id="61cd1646c0855fad"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/landingpages/graphql/LandingPagesGraphQLClient;-><init>()V
```


<a id="80ae6750d30dc0fb"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/landingpages/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="58e1458f9599dcd3"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/landingpages/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
