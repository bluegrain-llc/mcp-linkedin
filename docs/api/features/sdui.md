# sdui: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [emit](#ccbe6b294408e26f) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [buildTextShareIntent](#e774f4ab4cbe1c26) | arg0: java.lang.String |  |
| [invoke](#84cf924ed393ebac) | arg0: java.lang.Object | voyagerIdentityDashProfileEducations.2f53e74bf4628adfaa651188bba767ea, voyagerIdentityDashProfilePositions.9ccec26be2b2c99f3bcf197cab095b76 |
| [getTransformedComponent](#4875e5746932b272) | arg0: com.linkedin.sdui.transformer.impl.ComponentInfoProvider, arg1: proto.sdui.components.core.Component, arg2: com.linkedin.sdui.viewdata.ComponentProperties, arg3: com.linkedin.sdui.TransformContext, arg4: com.linkedin.sdui.viewdata.ParentLayoutInfo, arg5: com.linkedin.android.litrackingcompose.ui.ViewNameHierarchyNode |  |
| [transform](#d822fb4afd794e1e) | arg0: com.linkedin.sdui.transformer.ComponentWrapper, arg1: com.linkedin.sdui.TransformContext, arg2: java.lang.String, arg3: com.linkedin.android.infra.sdui.state.StateKey, arg4: com.linkedin.android.litrackingcompose.ui.ViewNameHierarchyNode, arg5: boolean, arg6: boolean, arg7: boolean |  |
| [invoke](#59c1ecc4181d6cf2) | arg0: java.lang.Object |  |
| [toMediaList](#0799a13ddc1c57ba) | arg0: java.util.ArrayList, arg1: java.lang.String, arg2: long, arg3: java.lang.String, arg4: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [writeCutoutMediaList](#072a66f9c7df2ef1) | arg0: com.linkedin.sdui.transformer.impl.moonshots.stickercutout.StickerPhotoCutoutResult |  |
| [transform](#8a241ebb97d4f6cb) | arg0: com.linkedin.sdui.transformer.ComponentWrapper, arg1: com.linkedin.sdui.TransformContext |  |
| [invoke](#c2a5e4780215735a) |  |  |
| [invoke](#00da61cb0d8b6096) | arg0: java.lang.Object |  |

<a id="ccbe6b294408e26f"></a>

## emit

DEX: `classes7.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/sdui/DerivedStateFlow$collect$2;->emit(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/guide/bionic/GuideBionicMailboxProvider;`, `Lcom/linkedin/android/messenger/data/feature/MessageComposerImpl;`, `Lcom/linkedin/android/messenger/data/model/PostSendEvent$Success;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/revenue/conversions/ConversionUseCase;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/revenue/conversions/ConversionUseCaseType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.

<a id="e774f4ab4cbe1c26"></a>

## buildTextShareIntent

DEX: `classes7.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/sdui/ThirdPartyShareAppInfoKt;->buildTextShareIntent(Ljava/lang/String;)Landroid/content/Intent;
```


<a id="84cf924ed393ebac"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/sdui/transformer/impl/CardTransformer$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Persisted queries: `voyagerIdentityDashProfileEducations.2f53e74bf4628adfaa651188bba767ea`, `voyagerIdentityDashProfilePositions.9ccec26be2b2c99f3bcf197cab095b76`.
Response fields: `createIdentityDashProfileEducations`, `createIdentityDashProfilePositions`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/EducationForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerificationInputType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerificationUseCase;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PositionForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/OverflowMenuItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/PagedListComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/restli/common/EmptyRecord$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/common/DateRangeForCreate$Builder;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;`, `Lcom/linkedin/android/profile/components/view/InlineVerificationComponentPresenter;`, `Lcom/linkedin/android/profile/components/view/InlineVerificationComponentViewData;`, `Lcom/linkedin/android/profile/components/view/ProfileOverflowMenuItemComponentViewData;`, `Lcom/linkedin/android/profile/edit/FetchProfileEditFormArguments;`, `Lcom/linkedin/android/profile/edit/ProfileEditFormPageFeature;`, `Lcom/linkedin/android/profile/edit/ProfileEditFormPageRecommendationFeature$RecommendationFormPageData;`, `Lcom/linkedin/android/profile/edit/builder/ProfileBuilderEntityUpdate$Education;`, `Lcom/linkedin/android/profile/edit/builder/ProfileBuilderEntityUpdate$Position;`, `Lcom/linkedin/android/sharing/framework/DetourPreviewViewData;`, `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.

<a id="4875e5746932b272"></a>

## getTransformedComponent

DEX: `classes7.dex`. Return: `com.linkedin.sdui.viewdata.SduiComponentViewData`.

```text
Lcom/linkedin/sdui/transformer/impl/ComponentTransformer;->getTransformedComponent(Lcom/linkedin/sdui/transformer/impl/ComponentInfoProvider;Lproto/sdui/components/core/Component;Lcom/linkedin/sdui/viewdata/ComponentProperties;Lcom/linkedin/sdui/TransformContext;Lcom/linkedin/sdui/viewdata/ParentLayoutInfo;Lcom/linkedin/android/litrackingcompose/ui/ViewNameHierarchyNode;)Lcom/linkedin/sdui/viewdata/SduiComponentViewData;
```


<a id="d822fb4afd794e1e"></a>

## transform

DEX: `classes7.dex`. Return: `com.linkedin.android.infra.sdui.viewmodel.SduiPagedList`.

```text
Lcom/linkedin/sdui/transformer/impl/PaginationComponentsTransformer;->transform(Lcom/linkedin/sdui/transformer/ComponentWrapper;Lcom/linkedin/sdui/TransformContext;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/state/StateKey;Lcom/linkedin/android/litrackingcompose/ui/ViewNameHierarchyNode;ZZZ)Lcom/linkedin/android/infra/sdui/viewmodel/SduiPagedList;
```


<a id="59c1ecc4181d6cf2"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/sdui/transformer/impl/ScreenTransformer$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pages/organization/OrganizationAggregateResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/ArticleSegment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/ClusterType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredActivityType;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/publishing/reader/aiarticle/AiArticleReaderFeature;`. See the model inventory for field types.

<a id="0799a13ddc1c57ba"></a>

## toMediaList

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/sdui/transformer/impl/media/CaptionsFormTransformer;->toMediaList(Ljava/util/ArrayList;Ljava/lang/String;JLjava/lang/String;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="072a66f9c7df2ef1"></a>

## writeCutoutMediaList

DEX: `classes4.dex`. Return: `com.linkedin.sdui.transformer.impl.moonshots.stickercutout.StickerCutoutResult$Ready`.

```text
Lcom/linkedin/sdui/transformer/impl/moonshots/stickercutout/MlKitStickerSubjectSegmenter;->writeCutoutMediaList(Lcom/linkedin/sdui/transformer/impl/moonshots/stickercutout/StickerPhotoCutoutResult;)Lcom/linkedin/sdui/transformer/impl/moonshots/stickercutout/StickerCutoutResult$Ready;
```


<a id="8a241ebb97d4f6cb"></a>

## transform

DEX: `classes4.dex`. Return: `com.linkedin.sdui.viewdata.video.VideoSingleViewData`.

```text
Lcom/linkedin/sdui/transformer/impl/video/VideoSingleTransformer;->transform(Lcom/linkedin/sdui/transformer/ComponentWrapper;Lcom/linkedin/sdui/TransformContext;)Lcom/linkedin/sdui/viewdata/video/VideoSingleViewData;
```

Model declarations: `Lproto/sdui/components/core/media/MediaPrefetchQualityLevel;`. See the model inventory for field types.

<a id="c2a5e4780215735a"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/sdui/viewdata/SplitViewViewData$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/sdui/viewdata/text/TextModelViewData;`. See the model inventory for field types.

<a id="00da61cb0d8b6096"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/sdui/viewdata/expressions/ColorChoiceViewData$getColorExpression$2;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/FeedbackData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Share;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponse;`, `Lcom/linkedin/android/pegasus/gen/voyager/search/SearchType;`, `Lcom/linkedin/android/profile/recentactivity/ProfileContentFirstRecentActivityData;`, `Lcom/linkedin/android/profile/recentactivity/ProfileRecentActivityV3FragmentBodyViewData;`, `Lcom/linkedin/android/profile/toplevel/ViewModelCoreModule$UrnTrigger;`. See the model inventory for field types.
