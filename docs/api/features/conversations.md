# conversations: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onChanged](#bbdfea726719c4cb) | arg0: java.lang.Object |  |
| [onChanged](#44490cf34222c772) | arg0: java.lang.Object |  |
| [onViewCreated](#5fe26906689e096f) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [fetchSingleComment](#8bce91144b08a7f4) | arg0: com.linkedin.android.pegasus.gen.common.Urn |  |
| [onChanged](#b93b0687b67f1d61) | arg0: java.lang.Object |  |
| [onViewCreated](#0550dcddd709edd5) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onChanged](#56d9e7a3115350c5) | arg0: java.lang.Object |  |
| [deleteComment](#8d356bf62cf8c7db) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [updateModelsWhenDeletingReplies](#4ab03ba2f575022f) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment, arg1: java.util.Set |  |
| [writeUpdateToCache](#ca43391fdf5e3ed0) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update |  |
| [handleEditCommentResponse](#10a9fc4aa5836471) | arg0: com.linkedin.android.architecture.data.Resource, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment |  |
| [handlePublishNormCommentSuccessEvent](#3faea7e27b1d4d02) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment |  |
| [saveUpdatedCommentToCache](#1c12eba52548ef66) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment |  |
| [setupCommentActionBanner](#11851c6d85450955) | arg0: int, arg1: java.lang.Throwable, arg2: boolean |  |
| [getNetworkErrorReasons](#03e5e25eaca5e24a) | arg0: com.linkedin.android.architecture.data.Resource, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment |  |
| [onChanged](#a97ecee2363245bc) | arg0: java.lang.Object |  |
| [<init>](#536e21eb35eda7e7) | arg0: com.linkedin.android.conversations.comments.CommentCreationManager, arg1: com.linkedin.android.infra.data.FlagshipSharedPreferences |  |
| [access$fetchHighlightedComment](#2d54ff1d94762efd) | arg0: com.linkedin.android.conversations.comments.CommentsFeatureImpl, arg1: com.linkedin.android.conversations.comments.CommentsFeature$CommentsFetchArgument, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.infra.acting.DashMemberActingEntity |  |
| [getRequestForPage](#c49e9c3588ad07b5) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerSocialDashComments.b3ab21bfb7ad22b2f1bcb3b38149a0cb |
| [<init>](#a0574aaf7afdfd48) | arg0: java.lang.String, arg1: com.linkedin.android.conversations.comments.CommentsRepositoryImpl, arg2: java.lang.String, arg3: int, arg4: java.lang.String, arg5: java.lang.String, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg7: int, arg8: com.linkedin.android.tracking.v2.event.PageInstance, arg9: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg10: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#cad7f38359bdbff1) |  |  |
| [<init>](#360eda25e5adc5b0) | arg0: java.lang.String, arg1: com.linkedin.android.conversations.comments.CommentsRepositoryImpl, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: java.util.Set, arg7: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#6552fb20c19cd9a6) | arg0: java.lang.String, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.conversations.comments.CommentsRepositoryImpl, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: java.util.Set, arg8: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#6721e4143168afc0) |  | voyagerSocialDashComments.8033a0107cfe3b64ffebc9eef95f2f37, voyagerSocialDashComments.a84e91d6baaa2d2018fdc49f21541de5 |
| [fetchComments$1](#2293f6cbdb7472e9) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.util.List, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.gen.restli.common.CollectionMetadata, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentsMetadata, arg7: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchComments](#259302d40a54c40d) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.util.List, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.gen.restli.common.CollectionMetadata, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentsMetadata, arg7: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchCommentsWithinRange](#536b0cb64ebec9a9) | arg0: java.lang.String, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg3: int, arg4: int, arg5: java.lang.String, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: java.lang.String, arg8: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchSingleComment](#a21e45d17b194482) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: java.util.Set |  |
| [create](#7faaf9da83477a08) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: com.linkedin.android.architecture.feature.FeatureViewModel |  |
| [fetchExternalUrlPreview](#1f7525c8824f0082) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [<init>](#f91d5a19508b6a0a) | arg0: com.linkedin.android.conversations.comments.GraphQLCommentActionsRepositoryImpl, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String, arg5: int |  |
| [getDataManagerRequest](#29304ba8c7edcefe) |  | voyagerSocialDashHideCommentAction.42dde3771a51671edde117e558ab9d46, voyagerSocialDashHideCommentAction.e0b625699dc0ad3e093ac92a0b53dfc0 |
| [editNormComment](#41565a29b2529fae) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.NormCommentForUpdateWithId, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [postNormCommentModelToNetwork](#761fff0f771bf4c4) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.NormComment, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.util.Set |  |
| [<init>](#909b420fd48502d2) | arg0: com.linkedin.android.conversations.comments.CommentsFeature$CommentsFetchArgument, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg2: com.linkedin.android.architecture.data.Resource, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [postNormCommentModelToNetwork](#4e32ac0f11a52703) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.NormComment, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentOrigin, arg5: java.util.Set |  |
| [onClick](#2848273c73ad0ed4) | arg0: android.content.DialogInterface, arg1: int |  |
| [onClick](#c71eb964fa76ac5f) | arg0: android.view.View |  |
| [onClick](#4c42aeb3b72aaa9e) | arg0: android.view.View |  |
| [<init>](#c9e05883966ecaba) | arg0: com.linkedin.android.infra.CachedModelStore, arg1: com.linkedin.android.conversations.comments.util.CommentMentionUtilsImpl, arg2: com.linkedin.android.conversations.comments.util.ConversationsTypeaheadUtils, arg3: com.linkedin.android.infra.acting.DashActingEntityUtil, arg4: com.linkedin.android.infra.BundledFragmentFactory, arg5: com.linkedin.android.infra.di.util.Reference, arg6: com.linkedin.android.infra.network.I18NManager, arg7: com.linkedin.android.infra.shared.MemberUtil, arg8: com.linkedin.android.infra.shared.PresenterLifecycleHelper, arg9: com.linkedin.android.sharing.framework.entity.NonMentionableEntityInsertListener, arg10: com.linkedin.android.litrackinglib.metric.Tracker |  |
| [invoke](#5b8c73fa203c64d0) | arg0: java.lang.Object |  |
| [onClick](#b89d27de8c9765b5) | arg0: android.view.View |  |
| [onReceiveContent](#9c4d9c8800f455d7) | arg0: android.view.View, arg1: androidx.core.view.ContentInfoCompat |  |
| [onLoadWithArgument](#7d4aa9dbc57b6fcf) | arg0: java.lang.Object |  |
| [fetchSocialDetail$1](#6bb3af1eaac8bf4d) |  |  |
| [<init>](#53fe3aa39d65ade7) | arg0: com.linkedin.android.conversations.comments.draft.CommentDraftManager, arg1: com.linkedin.android.infra.di.util.Reference, arg2: com.linkedin.android.infra.livedata.DebounceLiveDataUtil |  |
| [<init>](#839e54e43a76b2dd) | arg0: com.linkedin.android.infra.di.util.Reference, arg1: com.linkedin.android.feed.framework.core.FeedRenderContext$Factory, arg2: com.linkedin.android.feed.framework.plugin.comment.FeedCommentClickListeners, arg3: com.linkedin.android.conversations.component.comment.commentary.FeedCommentCommentaryTransformer |  |
| [fetchData](#9dda6e0b90d7bdc1) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getCommentLiveData](#98c3e525260b2336) | arg0: com.linkedin.android.infra.CachedModelKey, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.architecture.clearable.ClearableRegistry, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.lang.String |  |
| [getComponents](#69e180460c91afee) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Comment, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg4: com.linkedin.android.conversations.comments.CommentDataModelMetadata, arg5: com.linkedin.android.conversations.comments.CommentsLegoFeature, arg6: com.linkedin.android.conversations.comments.CommentActionFeature, arg7: com.linkedin.android.conversations.comments.CommentBarFeature, arg8: com.linkedin.android.conversations.commentdetail.CommentDetailFeature, arg9: com.linkedin.android.conversations.lego.ConversationsLegoFeature, arg10: com.linkedin.android.conversations.comment.CommentTransformationConfig |  |
| [getDataManagerRequest](#48ee86643e8f634e) |  |  |
| [<clinit>](#490bf2dc97c20032) |  | voyagerFeedDashCommentPreSubmitFriction.479413b910819c6e275e9c8318045f60, voyagerFeedDashConversationStarters.d017a6bb10ddb3992c90fce915bbcea0, voyagerFeedDashCourtesyReminder.2c65399ae69e2e3ece4333a89f310397, voyagerSocialDashComments.59bca422f480a4cc0ce56ccd81181488, voyagerSocialDashComments.8ada653d14b465e4f86d3ed7dcbe6695, voyagerSocialDashComments.a84e91d6baaa2d2018fdc49f21541de5, voyagerSocialDashHideCommentAction.42dde3771a51671edde117e558ab9d46, voyagerSocialDashHideCommentAction.e0b625699dc0ad3e093ac92a0b53dfc0, voyagerSocialDashNormComments.cd3d2a3fd6c9b2881c7cac32847ec05e, voyagerSocialDashNormComments.e5d241e394f629991b5784eb2b358e59, voyagerSocialDashPollVotes.11751e23a3225db3d2681834428fa4cd, voyagerSocialDashReactions.e996ddaa8544fdbec4f17d40ad2d089a, voyagerSocialDashSocialDetails.4cbb3f6cb079021b35233b609c0635ec, voyagerSocialDashSocialDetails.861c8d9d14089eeb4d5e99d87a50edd7 |
| [<init>](#9784c2984cbf231b) |  |  |
| [fetchComments](#eedfe8bbe1e2a682) | arg0: java.lang.String, arg1: java.lang.Integer, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg5: java.lang.Integer | voyagerSocialDashComments.59bca422f480a4cc0ce56ccd81181488 |
| [<init>](#ee326b2cd394c219) | arg0: com.linkedin.android.infra.screen.ScreenObserverRegistry, arg1: com.linkedin.android.infra.viewmodel.FragmentViewModelProvider, arg2: com.linkedin.android.litrackinglib.metric.Tracker, arg3: com.linkedin.android.infra.tracking.FragmentPageTracker, arg4: com.linkedin.android.infra.feature.NavigationResponseStore, arg5: com.linkedin.android.promo.LegoTracker, arg6: com.linkedin.android.feed.framework.tracking.FeedActionEventTracker, arg7: com.linkedin.android.feed.framework.core.text.FeedTextViewModelUtils, arg8: com.linkedin.android.feed.framework.core.FeedRenderContext$Factory |  |
| [<clinit>](#dda2e930c4ad241d) |  | LAUNCH_ALERT |
| [getRequestForPage](#548879e00ade1b80) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerSocialDashReactions.e996ddaa8544fdbec4f17d40ad2d089a |
| [<init>](#dadc1df15d499ad4) | arg0: com.linkedin.android.conversations.socialdetail.SocialDetailRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg7: int, arg8: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#197788719288d9dc) | arg0: com.linkedin.android.pages.orgpage.viewwrapper.PagesViewWrapperRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.organization.pages.ViewContext, arg3: int, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.edgeinsightsanalytics.AnalyticsFilterQueryForInput, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#b070f36f5399b276) |  | voyagerOrganizationDashViewWrapper.4b15097539e1d556edb239f22043b85b, voyagerSocialDashSocialDetails.0a135e842db94df3307dc683cea978f2 |
| [<init>](#87e386a0a841d9ea) | arg0: com.linkedin.android.conversations.socialdetail.SocialDetailRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#14af198026275d09) | arg0: com.linkedin.android.conversations.socialdetail.SocialDetailRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#46acd43c3b0370f5) |  | voyagerSocialDashSocialDetails.09f2ee96209f62c74f10fdfd865139e2, voyagerSocialDashSocialDetails.4cbb3f6cb079021b35233b609c0635ec |
| [fetchSocialDetail](#1cad95f917bf12b1) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.CommentSortOrder, arg6: int |  |
| [fetchUpdate](#30ac0b5021c36d49) | arg0: com.linkedin.android.conversations.updatedetail.UpdateArgument, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [onChanged](#493e2a23aedef943) | arg0: java.lang.Object |  |
| [getTreeId](#ba8fc62134870d53) | arg0: java.lang.Throwable |  |
| [updateSocialActivityCountsByEntityUrns](#f893e9d4916f27f2) | arg0: java.util.ArrayList, arg1: boolean |  |
| [<clinit>](#575e91f45bbc505d) |  |  |
| [getDataBinder](#48d76ff4c730af04) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [onClick](#e6625406c4384fbd) | arg0: android.view.View | voyagerFeedDashUpdateFeedback.faab92b02f4997ea604d1525fcf2d71f |
| [<init>](#ed8d94a1fca082f6) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg2: com.linkedin.android.conversations.votesdetail.PollVoteRepository, arg3: com.linkedin.android.conversations.votesdetail.PollSummaryRepository, arg4: com.linkedin.android.rumclient.RumSessionProvider, arg5: com.linkedin.android.conversations.votesdetail.VotesDetailTransformer, arg6: com.linkedin.android.conversations.votesdetail.PollVoteTransformer, arg7: com.linkedin.android.conversations.votesdetail.VotesDetailErrorTransformer, arg8: java.lang.String, arg9: com.linkedin.android.messaging.messageentrypoint.DashMessageEntryPointTransformerV2 |  |
| [refreshPollSummary$1](#cc1142d0ae8720ed) |  |  |
| [onRequestComplete](#be64a35656814eb5) | arg0: java.util.Map, arg1: com.linkedin.android.datamanager.DataManagerException, arg2: int |  |

<a id="bbdfea726719c4cb"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/commentcontrols/CommentControlsBottomSheetFragment$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/conversations/commentcontrols/CommentControlItemViewData;`, `Lcom/linkedin/android/conversations/commentcontrols/CommentControlsBottomSheetFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="44490cf34222c772"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/commentcontrols/CommentControlsBottomSheetFragment$$ExternalSyntheticLambda4;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/conversations/commentcontrols/CommentControlsBottomSheetFragment$$ExternalSyntheticLambda4;`, `Lcom/linkedin/android/conversations/commentcontrols/CommentControlsFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions$Builder;`. See the model inventory for field types.

<a id="5fe26906689e096f"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/commentcontrols/CommentControlsBottomSheetFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/conversations/commentcontrols/CommentControlsBottomSheetFragment;`. See the model inventory for field types.

<a id="8bce91144b08a7f4"></a>

## fetchSingleComment

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/commentdetail/CommentDetailFeature;->fetchSingleComment(Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/conversations/commentdetail/CommentDetailFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="b93b0687b67f1d61"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/commentdetail/CommentDetailFragment$4;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/conversations/commentdetail/CommentDetailFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="0550dcddd709edd5"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/commentdetail/CommentDetailFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/conversations/commentdetail/CommentDetailFragment;`. See the model inventory for field types.

<a id="56d9e7a3115350c5"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentActionFeatureImpl$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/conversations/comments/CommentActionFeatureImpl$$ExternalSyntheticLambda1;`, `Lcom/linkedin/android/conversations/comments/CommentActionFeatureImpl;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/HideCommentAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="8d356bf62cf8c7db"></a>

## deleteComment

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentActionFeatureImpl;->deleteComment(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`. See the model inventory for field types.

<a id="4ab03ba2f575022f"></a>

## updateModelsWhenDeletingReplies

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentActionFeatureImpl;->updateModelsWhenDeletingReplies(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;Ljava/util/Set;)V
```

Model declarations: `Lcom/linkedin/android/conversations/comments/CommentActionFeatureImpl;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="ca43391fdf5e3ed0"></a>

## writeUpdateToCache

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentActionFeatureImpl;->writeUpdateToCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="10a9fc4aa5836471"></a>

## handleEditCommentResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentBarFeature;->handleEditCommentResponse(Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="3faea7e27b1d4d02"></a>

## handlePublishNormCommentSuccessEvent

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentBarFeature;->handlePublishNormCommentSuccessEvent(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`. See the model inventory for field types.

<a id="1c12eba52548ef66"></a>

## saveUpdatedCommentToCache

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentBarFeature;->saveUpdatedCommentToCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`. See the model inventory for field types.

<a id="11851c6d85450955"></a>

## setupCommentActionBanner

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentBarFeature;->setupCommentActionBanner(ILjava/lang/Throwable;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/common/Link;`. See the model inventory for field types.

<a id="03e5e25eaca5e24a"></a>

## getNetworkErrorReasons

DEX: `classes6.dex`. Return: `java.util.Set`.

```text
Lcom/linkedin/android/conversations/comments/CommentCreationFailureMetrics;->getNetworkErrorReasons(Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;)Ljava/util/Set;
```


<a id="a97ecee2363245bc"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentCreationManager$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/conversations/comments/CommentCreationManager$$ExternalSyntheticLambda2;`, `Lcom/linkedin/android/conversations/comments/CommentCreationRequest;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`. See the model inventory for field types.

<a id="536e21eb35eda7e7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentDataManager;-><init>(Lcom/linkedin/android/conversations/comments/CommentCreationManager;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;)V
```


<a id="2d54ff1d94762efd"></a>

## access$fetchHighlightedComment

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/CommentsFeatureImpl;->access$fetchHighlightedComment(Lcom/linkedin/android/conversations/comments/CommentsFeatureImpl;Lcom/linkedin/android/conversations/comments/CommentsFeature$CommentsFetchArgument;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/infra/acting/DashMemberActingEntity;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/CommentsFeature$CommentsFetchArgument;`. See the model inventory for field types.

<a id="c49e9c3588ad07b5"></a>

## getRequestForPage

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `socialDetailUrn` | `register:v11` | Unknown |
| `start` | `register:v12` | Unknown |
| `count` | `register:v13` | Unknown |
| `paginationToken` | `register:v2` | Unknown |
| `sortOrder` | `register:v0` | Unknown |
| `replySortOrder` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;->CHRONOLOGICAL Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;` | Unknown |
| `organizationActorUrn` | `register:v8` | Unknown |

Persisted queries: `voyagerSocialDashComments.b3ab21bfb7ad22b2f1bcb3b38149a0cb`.
Response fields: `socialDashCommentsBySocialDetail`.
Model declarations: `Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$$ExternalSyntheticLambda0;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="a0574aaf7afdfd48"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$fetchCommentsWithinRange$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl;Ljava/lang/String;ILjava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;ILcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="cad7f38359bdbff1"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$fetchCommentsWithinRange$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$fetchCommentsWithinRange$1;`. See the model inventory for field types.

<a id="360eda25e5adc5b0"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$fetchSingleComment$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="6552fb20c19cd9a6"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$fetchSingleComment$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="6721e4143168afc0"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$fetchSingleComment$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `replySortOrder` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;->CHRONOLOGICAL Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;` | Unknown |

Persisted queries: `voyagerSocialDashComments.8033a0107cfe3b64ffebc9eef95f2f37`, `voyagerSocialDashComments.a84e91d6baaa2d2018fdc49f21541de5`.
Model declarations: `Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl$fetchSingleComment$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="2293f6cbdb7472e9"></a>

## fetchComments$1

DEX: `classes3.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl;->fetchComments$1(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/MediatorLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="259302d40a54c40d"></a>

## fetchComments

DEX: `classes3.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl;->fetchComments(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/MediatorLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="536b0cb64ebec9a9"></a>

## fetchCommentsWithinRange

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl;->fetchCommentsWithinRange(Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;IILjava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="a21e45d17b194482"></a>

## fetchSingleComment

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/CommentsRepositoryImpl;->fetchSingleComment(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/Set;)Landroidx/lifecycle/LiveData;
```


<a id="7faaf9da83477a08"></a>

## create

DEX: `classes3.dex`. Return: `com.linkedin.android.infra.presenter.Presenter`.

```text
Lcom/linkedin/android/conversations/comments/DetailedContributionPresenterCreatorImpl;->create(Lcom/linkedin/android/architecture/viewdata/ViewData;Lcom/linkedin/android/architecture/feature/FeatureViewModel;)Lcom/linkedin/android/infra/presenter/Presenter;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/contribution/ContributionViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="1f7525c8824f0082"></a>

## fetchExternalUrlPreview

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/ExternalUrlPreviewRepository;->fetchExternalUrlPreview(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="f91d5a19508b6a0a"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/GraphQLCommentActionsRepositoryImpl$hideComment$1;-><init>(Lcom/linkedin/android/conversations/comments/GraphQLCommentActionsRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="29304ba8c7edcefe"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/conversations/comments/GraphQLCommentActionsRepositoryImpl$hideComment$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerSocialDashHideCommentAction.42dde3771a51671edde117e558ab9d46`, `voyagerSocialDashHideCommentAction.e0b625699dc0ad3e093ac92a0b53dfc0`.
Response fields: `doHideSocialDashHideCommentAction`, `doUndoHideSocialDashHideCommentAction`.
Model declarations: `Lcom/linkedin/android/conversations/comments/GraphQLCommentActionsRepositoryImpl$hideComment$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/HideCommentAction;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="41565a29b2529fae"></a>

## editNormComment

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/GraphQLCommentActionsRepositoryImpl;->editNormComment(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentForUpdateWithId;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="761fff0f771bf4c4"></a>

## postNormCommentModelToNetwork

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/GraphQLPendingCommentsRepositoryImpl;->postNormCommentModelToNetwork(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;)Landroidx/lifecycle/LiveData;
```


<a id="909b420fd48502d2"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/InternalCommentsFetchArgument;-><init>(Lcom/linkedin/android/conversations/comments/CommentsFeature$CommentsFetchArgument;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="4e32ac0f11a52703"></a>

## postNormCommentModelToNetwork

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/PendingCommentsRepositoryImpl;->postNormCommentModelToNetwork(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentOrigin;Ljava/util/Set;)Landroidx/lifecycle/LiveData;
```


<a id="2848273c73ad0ed4"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/action/CommentActionHandlerImpl$$ExternalSyntheticLambda2;->onClick(Landroid/content/DialogInterface;I)V
```

Model declarations: `Lcom/linkedin/android/conversations/comments/action/CommentActionHandlerImpl$$ExternalSyntheticLambda2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`. See the model inventory for field types.

<a id="c71eb964fa76ac5f"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/action/CommentControlMenuOnClickListener;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/conversations/comments/action/CommentControlMenuOnClickListener;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="4c42aeb3b72aaa9e"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/commentbar/CommentBarEditingHandler$createConfirmEditClickListener$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModelForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormComment$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="c9e05883966ecaba"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/commentbar/CommentBarMentionsHandler;-><init>(Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/conversations/comments/util/CommentMentionUtilsImpl;Lcom/linkedin/android/conversations/comments/util/ConversationsTypeaheadUtils;Lcom/linkedin/android/infra/acting/DashActingEntityUtil;Lcom/linkedin/android/infra/BundledFragmentFactory;Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/infra/shared/PresenterLifecycleHelper;Lcom/linkedin/android/sharing/framework/entity/NonMentionableEntityInsertListener;Lcom/linkedin/android/litrackinglib/metric/Tracker;)V
```


<a id="5b8c73fa203c64d0"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/conversations/comments/commentbar/CommentBarPostingHandler$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/CommentCreationRequest;`, `Lcom/linkedin/android/conversations/comments/CommentDataManager;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/actor/ActorComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentArticle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentArticle$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/NormCommentMediaForWrite$Builder;`. See the model inventory for field types.

<a id="b89d27de8c9765b5"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/commentbar/CommentBarPostingHandler$createPostClickListener$1;->onClick(Landroid/view/View;)V
```


<a id="9c4d9c8800f455d7"></a>

## onReceiveContent

DEX: `classes.dex`. Return: `androidx.core.view.ContentInfoCompat`.

```text
Lcom/linkedin/android/conversations/comments/commentbar/CommentBarPresenterUtils$$ExternalSyntheticLambda1;->onReceiveContent(Landroid/view/View;Landroidx/core/view/ContentInfoCompat;)Landroidx/core/view/ContentInfoCompat;
```


<a id="7d4aa9dbc57b6fcf"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/contribution/ContributionsViewerFeatureHelper$fetchSocialDetail$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/CommentsArgumentV2;`, `Lcom/linkedin/android/conversations/socialdetail/SocialDetailArgument;`. See the model inventory for field types.

<a id="6bb3af1eaac8bf4d"></a>

## fetchSocialDetail$1

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/contribution/ContributionsViewerFragment;->fetchSocialDetail$1()V
```

Model declarations: `Lcom/linkedin/android/conversations/comments/contribution/ContributionsViewerFeature;`. See the model inventory for field types.

<a id="53fe3aa39d65ade7"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/draft/CommentDraftTextWatcher;-><init>(Lcom/linkedin/android/conversations/comments/draft/CommentDraftManager;Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/infra/livedata/DebounceLiveDataUtil;)V
```


<a id="839e54e43a76b2dd"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/comments/mediaviewer/CommentMediaViewerCommentaryPresenterHelper;-><init>(Lcom/linkedin/android/infra/di/util/Reference;Lcom/linkedin/android/feed/framework/core/FeedRenderContext$Factory;Lcom/linkedin/android/feed/framework/plugin/comment/FeedCommentClickListeners;Lcom/linkedin/android/conversations/component/comment/commentary/FeedCommentCommentaryTransformer;)V
```


<a id="9dda6e0b90d7bdc1"></a>

## fetchData

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/comments/mediaviewer/CommentMediaViewerFeaturePlugin;->fetchData(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/conversations/comments/mediaviewer/CommentMediaViewerDataSource;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="98c3e525260b2336"></a>

## getCommentLiveData

DEX: `classes3.dex`. Return: `com.linkedin.consistency.ConsistentLiveData$2`.

```text
Lcom/linkedin/android/conversations/comments/mediaviewer/CommentMediaViewerFeaturePlugin;->getCommentLiveData(Lcom/linkedin/android/infra/CachedModelKey;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Lcom/linkedin/consistency/ConsistentLiveData$2;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`. See the model inventory for field types.

<a id="69e180460c91afee"></a>

## getComponents

DEX: `classes3.dex`. Return: `java.util.ArrayList`.

```text
Lcom/linkedin/android/conversations/component/comment/CommentPresenterCreatorHelper;->getComponents(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Lcom/linkedin/android/conversations/comments/CommentDataModelMetadata;Lcom/linkedin/android/conversations/comments/CommentsLegoFeature;Lcom/linkedin/android/conversations/comments/CommentActionFeature;Lcom/linkedin/android/conversations/comments/CommentBarFeature;Lcom/linkedin/android/conversations/commentdetail/CommentDetailFeature;Lcom/linkedin/android/conversations/lego/ConversationsLegoFeature;Lcom/linkedin/android/conversations/comment/CommentTransformationConfig;)Ljava/util/ArrayList;
```

Model declarations: `Lcom/linkedin/android/conversations/lego/ConversationsLegoFeature;`, `Lcom/linkedin/android/feed/framework/tracking/FeedTrackingDataModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/actor/ActorComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentActor;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Commenter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/HideCommentAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/HideCommentConfirmation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialActionPromptType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="48ee86643e8f634e"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/conversations/component/comment/CommentReshareInlineCalloutTransformer$$ExternalSyntheticLambda0;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="490bf2dc97c20032"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/graphql/ConversationsGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerFeedDashCommentPreSubmitFriction.479413b910819c6e275e9c8318045f60`, `voyagerFeedDashConversationStarters.d017a6bb10ddb3992c90fce915bbcea0`, `voyagerFeedDashCourtesyReminder.2c65399ae69e2e3ece4333a89f310397`, `voyagerSocialDashComments.59bca422f480a4cc0ce56ccd81181488`, `voyagerSocialDashComments.8ada653d14b465e4f86d3ed7dcbe6695`, `voyagerSocialDashComments.a84e91d6baaa2d2018fdc49f21541de5`, `voyagerSocialDashHideCommentAction.42dde3771a51671edde117e558ab9d46`, `voyagerSocialDashHideCommentAction.e0b625699dc0ad3e093ac92a0b53dfc0`, `voyagerSocialDashNormComments.cd3d2a3fd6c9b2881c7cac32847ec05e`, `voyagerSocialDashNormComments.e5d241e394f629991b5784eb2b358e59`, `voyagerSocialDashPollVotes.11751e23a3225db3d2681834428fa4cd`, `voyagerSocialDashReactions.e996ddaa8544fdbec4f17d40ad2d089a`, `voyagerSocialDashSocialDetails.4cbb3f6cb079021b35233b609c0635ec`, `voyagerSocialDashSocialDetails.861c8d9d14089eeb4d5e99d87a50edd7`.

<a id="9784c2984cbf231b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/graphql/ConversationsGraphQLClient;-><init>()V
```


<a id="eedfe8bbe1e2a682"></a>

## fetchComments

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/conversations/graphql/ConversationsGraphQLClient;->fetchComments(Ljava/lang/String;Ljava/lang/Integer;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;Ljava/lang/Integer;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `socialDetailUrn` | `parameter:arg0` | Unknown |
| `count` | `parameter:arg1` | Unknown |
| `organizationActorUrn` | `register:v5` | Unknown |
| `paginationToken` | `register:v6` | Unknown |
| `sortOrder` | `register:v7` | Unknown |
| `start` | `register:v8` | Unknown |

Persisted queries: `voyagerSocialDashComments.59bca422f480a4cc0ce56ccd81181488`.
Response fields: `socialDashCommentsBySocialDetail`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="ee326b2cd394c219"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/kindnessreminder/KindnessReminderFragment;-><init>(Lcom/linkedin/android/infra/screen/ScreenObserverRegistry;Lcom/linkedin/android/infra/viewmodel/FragmentViewModelProvider;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/tracking/FragmentPageTracker;Lcom/linkedin/android/infra/feature/NavigationResponseStore;Lcom/linkedin/android/promo/LegoTracker;Lcom/linkedin/android/feed/framework/tracking/FeedActionEventTracker;Lcom/linkedin/android/feed/framework/core/text/FeedTextViewModelUtils;Lcom/linkedin/android/feed/framework/core/FeedRenderContext$Factory;)V
```


<a id="dda2e930c4ad241d"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/lego/ConversationsLegoConfiguration;-><clinit>()V
```

Central routes: `LAUNCH_ALERT`.

<a id="548879e00ade1b80"></a>

## getRequestForPage

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/conversations/reactionsdetail/ReactionsDetailRepository$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `threadUrn` | `toString(register:v9)` | Unknown |
| `count` | `valueOf(register:v21)` | Unknown |
| `nonMemberActorUrn` | `register:v7` | Unknown |
| `paginationToken` | `register:v1` | Unknown |
| `reactionType` | `register:v6` | Unknown |
| `sortOrder` | `register:v5` | Unknown |
| `start` | `register:v11` | Unknown |

Persisted queries: `voyagerSocialDashReactions.e996ddaa8544fdbec4f17d40ad2d089a`.
Response fields: `socialDashReactionsByReactionType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsObjectCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Reaction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/ReactionsMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="dadc1df15d499ad4"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl$1;-><init>(Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;ILcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="197788719288d9dc"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl$1;-><init>(Lcom/linkedin/android/pages/orgpage/viewwrapper/PagesViewWrapperRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/pages/ViewContext;ILcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsFilterQueryForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="b070f36f5399b276"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationalPageUrn` | `toString(register:v5)` | Unknown |
| `context` | `register:v4` | Unknown |
| `organizationPeopleGrouping_profileCount` | `valueOf(register:v3)` | Unknown |
| `analyicsFilterInput` | `register:v2` | Unknown |
| `id` | `register:v2` | Unknown |
| `nonMemberActorUrn` | `register:v1` | Unknown |
| `sortOrder` | `register:v4` | Unknown |
| `start` | `register:v3` | Unknown |

Persisted queries: `voyagerOrganizationDashViewWrapper.4b15097539e1d556edb239f22043b85b`, `voyagerSocialDashSocialDetails.0a135e842db94df3307dc683cea978f2`.
Response fields: `organizationDashViewWrapperByOrganizationalPageAndContext`, `socialDashSocialDetailsById`.
Model declarations: `Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/pages/ViewWrapper;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="87e386a0a841d9ea"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl$3;-><init>(Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="14af198026275d09"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl$3;-><init>(Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="46acd43c3b0370f5"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerSocialDashSocialDetails.09f2ee96209f62c74f10fdfd865139e2`, `voyagerSocialDashSocialDetails.4cbb3f6cb079021b35233b609c0635ec`.
Model declarations: `Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl$3;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="1cad95f917bf12b1"></a>

## fetchSocialDetail

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/socialdetail/SocialDetailRepositoryImpl;->fetchSocialDetail(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentSortOrder;I)Landroidx/lifecycle/LiveData;
```


<a id="30ac0b5021c36d49"></a>

## fetchUpdate

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/conversations/updatedetail/UpdateDetailFeature;->fetchUpdate(Lcom/linkedin/android/conversations/updatedetail/UpdateArgument;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/conversations/updatedetail/UpdateDetailFeature;`. See the model inventory for field types.

<a id="493e2a23aedef943"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/updatedetail/UpdateDetailFragment$3$1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/conversations/updatedetail/UpdateDetailFragment$3$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;`. See the model inventory for field types.

<a id="ba8fc62134870d53"></a>

## getTreeId

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/conversations/util/ConversationsNetworkUtils;->getTreeId(Ljava/lang/Throwable;)Ljava/lang/String;
```


<a id="f893e9d4916f27f2"></a>

## updateSocialActivityCountsByEntityUrns

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/util/SocialActivityCountsUtil;->updateSocialActivityCountsByEntityUrns(Ljava/util/ArrayList;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`. See the model inventory for field types.

<a id="575e91f45bbc505d"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="48d76ff4c730af04"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/conversations/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="e6625406c4384fbd"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/votesdetail/PollVotePresenter$1;->onClick(Landroid/view/View;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `associatedSettingType` | `register:v0` | Unknown |

Persisted queries: `voyagerFeedDashUpdateFeedback.faab92b02f4997ea604d1525fcf2d71f`.
Response fields: `doTurnOnFeedSettingFeedDashUpdateFeedback`.
Model declarations: `Lcom/linkedin/android/conversations/comments/sortorder/CommentSortOrderViewData;`, `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/feed/framework/update/UpdateCollapseViewData$ActionSurveyConfirmationCollapseViewData;`, `Lcom/linkedin/android/pages/orgpage/actions/PagesOpenAdminInboxActionData;`, `Lcom/linkedin/android/pages/orgpage/actions/PagesOpenDropDownMenuActionData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/semaphore/ContentSource;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/report/ReportPostAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/nudge/NudgeTarget;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/survey/MultiSelectSurveyContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/survey/SurveyPillOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/ActionSurveyConfirmationComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/pages/components/DropdownMenu;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="ed8d94a1fca082f6"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/votesdetail/VotesDetailFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Lcom/linkedin/android/conversations/votesdetail/PollVoteRepository;Lcom/linkedin/android/conversations/votesdetail/PollSummaryRepository;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/conversations/votesdetail/VotesDetailTransformer;Lcom/linkedin/android/conversations/votesdetail/PollVoteTransformer;Lcom/linkedin/android/conversations/votesdetail/VotesDetailErrorTransformer;Ljava/lang/String;Lcom/linkedin/android/messaging/messageentrypoint/DashMessageEntryPointTransformerV2;)V
```


<a id="cc1142d0ae8720ed"></a>

## refreshPollSummary$1

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/votesdetail/VotesDetailFragment;->refreshPollSummary$1()V
```

Model declarations: `Lcom/linkedin/android/conversations/votesdetail/VotesDetailFragment;`. See the model inventory for field types.

<a id="be64a35656814eb5"></a>

## onRequestComplete

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/conversations/votesdetail/VotesDetailPagerAdapter$$ExternalSyntheticLambda0;->onRequestComplete(Ljava/util/Map;Lcom/linkedin/android/datamanager/DataManagerException;I)V
```
