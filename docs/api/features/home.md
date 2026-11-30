# home: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#d1225e47c049b162) | arg0: com.linkedin.android.infra.di.util.Reference, arg1: com.linkedin.android.infra.lix.LixHelper, arg2: android.os.Handler, arg3: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg4: com.linkedin.android.lixclient.LixManager, arg5: com.linkedin.android.lixclient.GuestLixManager, arg6: com.linkedin.android.networking.cookies.LinkedInHttpCookieManager, arg7: com.linkedin.android.networking.NetworkClient, arg8: com.linkedin.android.networking.interfaces.RequestFactory |  |
| [onClick](#eb70ab299bc4a91b) | arg0: android.content.DialogInterface, arg1: int | MARKETPLACES_DASH_REVIEW_INVITATION_FORM |
| [onRealTimeResourceReceived](#f6ef45784769eb58) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [onDrawerOpened](#208920739cf810c6) |  |  |
| [onViewCreated](#1a7dd9875be57a73) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [semaphoreNetworkManager](#9438efde0c617068) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.networking.interfaces.RequestFactory, arg2: com.linkedin.android.datamanager.DataRequestBodyFactory, arg3: com.linkedin.android.datamanager.DataResponseParserFactory, arg4: com.linkedin.android.infra.data.FlagshipSharedPreferences |  |
| [<clinit>](#281259994fe6cca3) |  |  |
| [getDataBinder](#0d4b64ec824e728e) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [onRefresh](#2ec8dd976b314983) |  | voyagerFeedDashIdentityModule.d79e43adbb9914d9e05159a6f760dcc5, voyagerFeedDashPackageRecommendations.30476746d388a9e5a1ad2cffcc46b8f7, voyagerIdentityDashProfiles.b0bf8b2acbad301f910d208c9b87c505 |
| [onRefresh](#978e73a3c9bde29e) |  | voyagerMessagingDashAffiliatedMailboxes.3e0739e97595e825a9bbf8a20c28e597 |
| [onResponse](#9f3cb2c7d6b71d74) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [transform](#301c3f20e4210917) | arg0: com.linkedin.android.home.navpanel.HomeNavPanelAggregateResponse |  |

<a id="d1225e47c049b162"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/home/CustomLixOverrideManager;-><init>(Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/infra/lix/LixHelper;Landroid/os/Handler;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/lixclient/LixManager;Lcom/linkedin/android/lixclient/GuestLixManager;Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;)V
```


<a id="eb70ab299bc4a91b"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/home/HomeBottomNavFragment$$ExternalSyntheticLambda27;->onClick(Landroid/content/DialogInterface;I)V
```

Central routes: `MARKETPLACES_DASH_REVIEW_INVITATION_FORM`.
Model declarations: `Lcom/linkedin/android/hiring/opento/InviteHiringPartnersFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/proposals/MarketplaceProjectProposalStatus;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="f6ef45784769eb58"></a>

## onRealTimeResourceReceived

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/home/HomeBottomNavFragment$$ExternalSyntheticLambda4;->onRealTimeResourceReceived(Lcom/linkedin/android/architecture/data/Resource;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="208920739cf810c6"></a>

## onDrawerOpened

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/home/HomeBottomNavFragment$6;->onDrawerOpened()V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`. See the model inventory for field types.

<a id="1a7dd9875be57a73"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/home/HomeBottomNavFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/AdaptiveTabSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`. See the model inventory for field types.

<a id="9438efde0c617068"></a>

## semaphoreNetworkManager

DEX: `classes3.dex`. Return: `com.linkedin.android.semaphore.api.NetworkManager`.

```text
Lcom/linkedin/android/home/HomeBottomNavFragment_Factory;->semaphoreNetworkManager(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/datamanager/DataRequestBodyFactory;Lcom/linkedin/android/datamanager/DataResponseParserFactory;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;)Lcom/linkedin/android/semaphore/api/NetworkManager;
```


<a id="281259994fe6cca3"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/home/nav/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="0d4b64ec824e728e"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/home/nav/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="2ec8dd976b314983"></a>

## onRefresh

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/home/navpanel/HomeNavPanelFeature$1;->onRefresh()Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `recommendedEntityType` | `build(register:v1)` | Unknown |

Persisted queries: `voyagerFeedDashIdentityModule.d79e43adbb9914d9e05159a6f760dcc5`, `voyagerFeedDashPackageRecommendations.30476746d388a9e5a1ad2cffcc46b8f7`, `voyagerIdentityDashProfiles.b0bf8b2acbad301f910d208c9b87c505`.
Response fields: `feedDashIdentityModuleByModuleType`, `feedDashPackageRecommendationsByEntityCriteriaRecommendations`, `identityDashProfilesByMe`.
Model declarations: `Lcom/linkedin/android/groups/dash/entity/GroupsEntityFeature;`, `Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachQueryContextUnionForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachQueryContextV2ForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/nav/identitymodule/IdentityModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedEntityType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedPackage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationProductState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationsSummaryType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="978e73a3c9bde29e"></a>

## onRefresh

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/home/navpanel/HomeNavPanelFeature$4;->onRefresh()Landroidx/lifecycle/LiveData;
```

Persisted queries: `voyagerMessagingDashAffiliatedMailboxes.3e0739e97595e825a9bbf8a20c28e597`.
Response fields: `messagingDashAffiliatedMailboxesAll`.
Model declarations: `Lcom/linkedin/android/hiring/hero/HiringResumeFeature;`, `Lcom/linkedin/android/hiring/promote/JobPromotionAffordableOfferFeature;`, `Lcom/linkedin/android/hiring/promote/JobPromotionBaseFeature;`, `Lcom/linkedin/android/hiring/promote/JobPromotionFreeCreditFeature;`, `Lcom/linkedin/android/hiring/promote/JobPromotionFreeTrialFeature;`, `Lcom/linkedin/android/hiring/promote/JobPromotionOfferBaseFeature;`, `Lcom/linkedin/android/live/LiveStreamViewerFeature;`, `Lcom/linkedin/android/marketplaces/servicemarketplace/ratingandreview/MarketplacesReviewFormFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/jobdetails/CardSectionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AffiliatedMailbox;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="9f3cb2c7d6b71d74"></a>

## onResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/home/navpanel/HomeNavPanelRepository$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="301c3f20e4210917"></a>

## transform

DEX: `classes3.dex`. Return: `java.util.AbstractList`.

```text
Lcom/linkedin/android/home/navpanel/HomeNavPanelTransformer;->transform(Lcom/linkedin/android/home/navpanel/HomeNavPanelAggregateResponse;)Ljava/util/AbstractList;
```

Model declarations: `Lcom/linkedin/android/home/navpanel/HomeNavPanelAggregateResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/nav/identitymodule/IdentityModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/nav/identitymodule/IdentityWidget;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/nav/identitymodule/IdentityWidgetType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedEntityType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedGenericEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedGenericEntityContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedPackage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipStatus;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/business-card`.
