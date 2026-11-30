# feed: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onCreate](#9def38a1265c6180) | arg0: android.os.Bundle |  |
| [provideAdditionalAttachments](#81c19e4d85c49dc2) |  |  |
| [refreshFeed](#7ba2829e28ad436b) |  |  |
| [invoke](#0e2b43cb9a8c6f8f) |  |  |
| [invoke](#a86bcbe69a75bab5) | arg0: java.lang.Object |  |
| [<clinit>](#4f21a959517a895f) |  |  |
| [newInstance](#63dc679d4528642b) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.datamanager.CacheRepository, arg2: com.linkedin.android.feed.framework.graphql.FeedFrameworkGraphQLClient |  |
| [newInstance](#5b27d9199a0de96d) | arg0: com.linkedin.android.infra.navigation.DialogFragmentProvider, arg1: com.linkedin.android.infra.network.I18NManager, arg2: com.linkedin.android.litrackinglib.metric.Tracker, arg3: com.linkedin.android.feed.framework.tracking.FeedActionEventTracker, arg4: com.linkedin.android.infra.CachedModelStore, arg5: com.linkedin.android.infra.lix.LixHelper, arg6: com.linkedin.android.feed.framework.UpdatesStateChangeManager, arg7: com.linkedin.android.infra.data.FlagshipDataManager, arg8: com.linkedin.android.datamanager.CacheRepository, arg9: com.linkedin.android.feed.framework.action.clicklistener.FeedCommonUpdateClickListeners, arg10: com.linkedin.android.infra.shared.BannerUtil, arg11: com.linkedin.android.feed.framework.tracking.FeedAccessoryImpressionEventHandler$Factory, arg12: com.linkedin.android.feed.framework.graphql.FeedFrameworkGraphQLClient, arg13: com.linkedin.android.promo.LegoTracker |  |
| [onResponse](#6ef668b317059980) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [toggleNetworkOff](#5e531da758051703) | arg0: java.util.Map |  |
| [toggleNetworkOn](#3ae0a7eff3f12bf7) | arg0: java.util.Map |  |
| [newWhatsAppActionClickListener](#93f08383746f26bd) | arg0: com.linkedin.android.feed.framework.presentercreator.update.UpdateContext, arg1: java.lang.String |  |
| [onClick](#f7f1e15f4594c3fc) | arg0: android.view.View |  |
| [getToggleActionRequester](#7f4dbcc409e220f2) | arg0: com.linkedin.data.lite.DataTemplate, arg1: com.bitmovin.analytics.DefaultCollector | voyagerIdentityDashProfileFeaturedItemCards.25ab06aa2fb895476d8581af39591882, voyagerIdentityDashProfileFeaturedItemCards.6d79afddc3a7eb4b6e5ec358fd055fb2 |
| [onResponse](#3880951aba4f36c9) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<init>](#86c70a3e69f80f92) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.infra.shared.BannerUtil, arg2: com.linkedin.android.infra.accessibility.AccessibilityAnnouncer, arg3: com.linkedin.android.infra.network.I18NManager, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: java.lang.String, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.FollowingState, arg7: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.actions.follow.CompanyFollowingTrackingContextModule, arg8: boolean, arg9: com.linkedin.android.pem.PemTracker, arg10: com.linkedin.android.litrackinglib.metric.Tracker | FEED_FOLLOWING_STATES_DASH |
| [toggleNetworkOff](#92ed95ae694c19a3) | arg0: java.util.Map |  |
| [toggleNetworkOn](#13d6762b398fccba) | arg0: java.util.Map |  |
| [toggleUiOff](#4b677a2c2b243c35) |  |  |
| [toggleUiOn](#38b6670ebd9df7ff) |  |  |
| [onClick](#2816dcb335562b2d) | arg0: android.view.View |  |
| [onClick](#4ab5f9953f7bf32e) | arg0: android.view.View |  |
| [onProceed](#bd8ef2b21c3663f3) | arg0: java.lang.Integer, arg1: java.lang.String |  |
| [hasGraphQLErrors](#19389013a5a0db51) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [requestFinished](#2ca2da06ef2c1b71) | arg0: com.linkedin.android.datamanager.DataStoreResponse, arg1: boolean, arg2: int, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.ReactionType, arg5: java.lang.Long, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.sensors.CounterMetric |  |
| [updateNetworkState](#11411299923b9ca2) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.ReactionType, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.ReactionType, arg2: java.lang.Long, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata | voyagerSocialDashReactions.315cef4773de8e3a0ddad7655cc1685f, voyagerSocialDashReactions.846a42c007e6a1741763e9f23956ea0b, voyagerSocialDashReactions.fd68eadaf15da416b0d839e21399b763 |
| [updateUiState](#08c692281aa7fe5b) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.ReactionType, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.ReactionType, arg2: java.lang.Long, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [refresh](#cc277c21c4b0d1b2) | arg0: int, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.Urn |  |
| [getSaveStateRequester](#c191fc3fc46bc8ee) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SaveState, arg1: boolean | voyagerFeedDashSaveStates.26886775a6d430481be84c4ca2eb1a5f |
| [getToggleActionRequester](#bf4b8bd7489faaf6) | arg0: com.linkedin.data.lite.DataTemplate, arg1: com.bitmovin.analytics.DefaultCollector |  |
| [<init>](#e9de2c0a763c0401) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SaveState, arg2: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg3: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg4: com.linkedin.android.feed.framework.action.savestate.SaveStateBannerProvider |  |
| [<init>](#dcae2ab8188a5be1) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.actions.feature.FeatureAction, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: com.linkedin.android.feed.framework.action.featureaction.FeatureActionBannerProvider, arg3: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg4: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder |  |
| [toggleUiOff](#3ff2265a6b39f165) |  |  |
| [toggleUiOn](#55fcf02256ffe1f3) |  |  |
| [<init>](#2a2bc8574fbe6d3d) | arg0: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.publishing.SubscribeAction, arg4: com.linkedin.android.feed.framework.action.subscribe.SubscribeAutoFollowBannerProvider |  |
| [toggleNetworkOn](#f7a2bb3e75896de1) | arg0: java.util.Map |  |
| [toggleUi](#da24d32a619e9646) | arg0: boolean |  |
| [getToggleActionRequester](#4e21108c426dee5b) | arg0: com.linkedin.data.lite.DataTemplate, arg1: com.bitmovin.analytics.DefaultCollector | voyagerPublishingDashSeriesSubscribers.6a709bc66caf46ce7344485992bde5ba, voyagerPublishingDashSeriesSubscribers.9c6c4999b7fad19b16bfe31a803959e9 |
| [fetchTranslation](#b5791dbd57179448) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: androidx.databinding.ObservableField, arg2: java.util.Map, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata | voyagerFeedDashDynamicTranslations.21d67cc823b4a45d607f870bd7a84269 |
| [handleEnableDisableCommentAction](#b5c0ba1a01dcdc88) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.social.SocialDetail, arg1: androidx.collection.ArrayMap, arg2: boolean | FEED_SOCIAL |
| [onClick](#843175161724b8a1) | arg0: android.content.DialogInterface, arg1: int | voyagerContentcreationDashShares.30bc852fbcf60ffd4dfaf428ac2ccfd1 |
| [onResponse](#b911119dabbf72d9) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [onClick](#d1ee10c0e6a0bcc3) | arg0: android.content.DialogInterface, arg1: int |  |
| [publishActionToServer](#9cec1b92d6fff214) | arg0: androidx.collection.ArrayMap, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.datamanager.interfaces.RecordTemplateListener |  |
| [publishFeedbackAction](#bc4807818310ff01) | arg0: androidx.collection.ArrayMap, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.controlmenu.AssociatedSettingType | voyagerFeedDashUpdateFeedback.46392e3c45b16ecca40508fabcb2b9ab |
| [publishRemoveConnectionAction](#ec526f7c339c5071) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: androidx.collection.ArrayMap, arg2: com.linkedin.android.datamanager.interfaces.RecordTemplateListener | MY_NETWORK_CONNECT_DASH |
| [publishUndoFeedbackAction](#d506608b5ea3e64e) | arg0: androidx.collection.ArrayMap, arg1: com.linkedin.android.pegasus.gen.common.Urn | voyagerFeedDashUpdateFeedback.27ec6f4a27da65e6f4a9338f8195f37d |
| [toUpdateControlsModel](#32c2077f818148fb) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update | voyagerFeedDashHidePostAction.b154114f4a31bfa43421eadcd29a889c |
| [fetchRelatedItems](#43867534e1239b34) | arg0: com.linkedin.android.feed.framework.action.updateattachment.UpdateAttachmentContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.TriggerAction, arg2: java.util.List, arg3: java.util.Map | voyagerFeedDashAttachments.3ce2dc07840e79bc38b1f62a2c6df61a |
| [onClick](#5620387b527baf5d) | arg0: android.view.View |  |
| [<clinit>](#59f2aecae0576c97) |  | inSessionRelevanceVoyagerFeedDashClientSignal.4798d0f0b4813e4787c167a76e2336ec, inSessionRelevanceVoyagerFeedDashClientSignal.8c8e637b84ff29e4b7eaa9a49072616c, voyagerContentcreationDashShares.30bc852fbcf60ffd4dfaf428ac2ccfd1, voyagerContentcreationDashShares.5ac0f705581f8b9527f322871a03ee3d, voyagerFeedDashAttachments.3ce2dc07840e79bc38b1f62a2c6df61a, voyagerFeedDashDynamicTranslations.21d67cc823b4a45d607f870bd7a84269, voyagerFeedDashDynamicTranslations.d92db237590abf182ae5828483a91878, voyagerFeedDashFrameworksMiniUpdates.2788989bfbf2f445319182f99b47b6cc, voyagerFeedDashHidePostAction.b154114f4a31bfa43421eadcd29a889c, voyagerFeedDashPagesPostCollaborations.7016759cb45780057fa096312c14c01f, voyagerFeedDashPollsPollSummary.9f5c37df61238b0a4ad9240c9755f8f3, voyagerFeedDashPremiumSuperLikeStatus.ebbbd4b93e09d40cefe2cde0abf5686f, voyagerFeedDashSaveStates.26886775a6d430481be84c4ca2eb1a5f, voyagerFeedDashShortlinks.7c68ec2eafc72c59ee26e755b898d92b, voyagerFeedDashSponsoredUpdates.2473d31bee24c35806f3d5406e6541d3, voyagerFeedDashUpdateActions.c9574c080d218a23f81b0d0834fd1883, voyagerFeedDashUpdateFeedback.0ba2e6ad3c3dcf230571fc1f243671f2, voyagerFeedDashUpdateFeedback.27ec6f4a27da65e6f4a9338f8195f37d, voyagerFeedDashUpdateFeedback.46392e3c45b16ecca40508fabcb2b9ab, voyagerFeedDashUpdateFeedback.faab92b02f4997ea604d1525fcf2d71f, voyagerFeedDashUpdates.152c36e5ad20eff1c3b69531d534db32, voyagerFeedDashUpdates.5f0daf4e88c68281f1fac9d328bc386e, voyagerFeedDashUpdates.bc35bc99d3bb62264f560bcda721b46a, voyagerIdentityDashProfileFeaturedItemCards.25ab06aa2fb895476d8581af39591882, voyagerIdentityDashProfileFeaturedItemCards.6d79afddc3a7eb4b6e5ec358fd055fb2, voyagerPublishingDashSeriesSubscribers.6a709bc66caf46ce7344485992bde5ba, voyagerPublishingDashSeriesSubscribers.9c6c4999b7fad19b16bfe31a803959e9, voyagerSocialDashPollVotes.18f0169be6e57dced8206bf3465ed5fc, voyagerSocialDashPollVotes.3f3a224fe4f900d90add90c8095a4eb7, voyagerSocialDashPollVotes.686cdba82be7dc6f851fea7ab0a963d8, voyagerSocialDashReactions.315cef4773de8e3a0ddad7655cc1685f, voyagerSocialDashReactions.846a42c007e6a1741763e9f23956ea0b, voyagerSocialDashReactions.fd68eadaf15da416b0d839e21399b763 |
| [<init>](#5bba7c4c3de8aff2) |  |  |
| [feedSingleUpdateByBackendUrnOrNss](#1d274c5e17414e4a) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SponsoredContentViewContext, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.UpdateDetailEntryPoint, arg5: java.lang.String | voyagerFeedDashUpdates.5f0daf4e88c68281f1fac9d328bc386e |
| [feedUpdateById](#2df5245b310d0d10) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String | voyagerFeedDashUpdates.152c36e5ad20eff1c3b69531d534db32 |
| [fetchPollSummaryByPollSummaryUrn](#4a1d181d4a6d87ef) | arg0: java.lang.String, arg1: java.lang.String | voyagerFeedDashPollsPollSummary.9f5c37df61238b0a4ad9240c9755f8f3 |
| [<clinit>](#3754bc50790f176d) |  |  |
| [getDataBinder](#4f50fb21e322ac93) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [onClick](#cf99f33bc0c62f6e) | arg0: android.view.View |  |
| [doBuild](#70fd4f6c96295725) |  |  |
| [bindDocument](#e5ce69676f0e92fa) | arg0: com.linkedin.android.feed.framework.view.plugin.databinding.FeedDocumentPresenterBinding |  |
| [toFeedDocumentPresenter](#e859ba7eb67f84b4) | arg0: com.linkedin.android.feed.framework.presentercreator.update.UpdateContext, arg1: com.linkedin.android.pegasus.merged.gen.documentcontent.Document, arg2: com.linkedin.android.documentviewer.core.DocumentAppendixContent |  |
| [handleVoteError](#eac522b871faa876) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.dynamicpolls.DynamicPollCurrentQuestion, arg1: java.lang.Integer |  |
| [vote](#6fd89435fe539813) | arg0: java.util.List, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.dynamicpolls.DynamicPollCurrentQuestion | FEED_DASH_DYNAMIC_POLL_VOTES |
| [handleRecommendGroupPostAction](#44936fa8cfb7ce44) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: int |  |
| [toPresenters](#a583975cbb431bf8) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update |  |
| [createBaseVideoClickListener](#2d2e8d51c9df7226) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg2: java.lang.String, arg3: com.linkedin.android.feed.framework.tracking.FeedTrackingDataModel, arg4: java.util.Map, arg5: com.linkedin.android.feed.framework.plugin.linkedinvideo.VideoFetchConfig, arg6: boolean |  |
| [createLinkedInVideoComponentClickListener](#2316c9ae1406a04e) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.linkedinvideo.LinkedInVideoComponent, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.metadata.UpdateMetadata, arg4: com.linkedin.android.feed.framework.plugin.linkedinvideo.VideoFetchConfig |  |
| [setup$1](#18c36a25785144d9) |  |  |
| [onClick](#c0a6824887215386) | arg0: android.view.View | FEED_DASH_FEEDBACK_FORM, voyagerSocialDashPollVotes.18f0169be6e57dced8206bf3465ed5fc |
| [onResponse](#fbb400729cbdd127) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [performVote](#27653deae074c284) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.polls.PollOption, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.polls.PollSummary, arg2: int, arg3: boolean, arg4: androidx.databinding.ObservableBoolean | voyagerSocialDashPollVotes.3f3a224fe4f900d90add90c8095a4eb7, voyagerSocialDashPollVotes.686cdba82be7dc6f851fea7ab0a963d8 |
| [getToggleActionRequester](#453d5954ea5267b9) | arg0: com.linkedin.data.lite.DataTemplate, arg1: com.bitmovin.analytics.DefaultCollector | SCHEDULED_CONTENT_DASH_VIEWER_STATE |
| [toggleNetworkOn](#7998514099954ae3) | arg0: java.util.Map |  |
| [toggleUi$1](#3caa8055f68831a0) | arg0: boolean |  |
| [updatePosition](#7181bff161da76d8) | arg0: com.linkedin.android.feed.framework.presenter.update.overlay.FeedUpdateOverlayModel, arg1: androidx.databinding.ViewDataBinding, arg2: android.widget.FrameLayout |  |
| [updatePosition](#9402b296cb086d04) | arg0: com.linkedin.android.feed.framework.presenter.update.overlay.FeedUpdateOverlayModel, arg1: androidx.databinding.ViewDataBinding, arg2: android.widget.FrameLayout |  |
| [<clinit>](#f6ee25fe8f7349d4) |  |  |
| [createUpdatePresenterBuilder](#bf811ba6472b24ed) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg1: com.linkedin.android.feed.framework.core.FeedRenderContext, arg2: com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig, arg3: java.util.ArrayList, arg4: int |  |
| [<clinit>](#a19e0f3d3c41cdec) |  |  |
| [fetchSuperLikeStatus](#a11ea27c164117ca) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [onResponse](#035ddfe50303dadb) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<init>](#b32068b19558ca5f) | arg0: java.lang.String, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: int, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg9: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#33bc454b14314e47) | arg0: java.lang.String, arg1: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.String, arg5: int, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg8: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#970650ac037b1b3f) |  | voyagerFeedDashUpdates.bc35bc99d3bb62264f560bcda721b46a |
| [<init>](#6cbc36ee73c97af4) | arg0: java.lang.String, arg1: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SponsoredContentViewContext, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.UpdateDetailEntryPoint, arg7: int, arg8: com.linkedin.android.tracking.v2.event.PageInstance, arg9: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg10: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#e47df604eb823f6c) |  |  |
| [access$onSingleUpdateGraphQLResponse](#47fa87fc84198be5) | arg0: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg1: com.linkedin.android.datamanager.DataStoreResponse |  |
| [fetchUpdate](#065abbc6558d07e0) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: int, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: java.lang.String, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: java.lang.String, arg8: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchUpdateForLegacyDeeplink](#bd25f68f0db98ee0) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: java.lang.String, arg2: int, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: java.lang.String, arg7: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SponsoredContentViewContext, arg8: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.social.UpdateDetailEntryPoint, arg9: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchUpdateWithSlug](#c38321d8ea0dd9e9) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: java.lang.String, arg2: int, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: java.lang.String, arg7: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [onResponse](#1daab4ef5824c0e0) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [onNetworkRetry](#518800961f99b77d) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [create$default](#c86e15b207219284) | arg0: com.linkedin.android.feed.framework.repo.updates.UpdatesRepositoryConfigFactory, arg1: com.linkedin.android.infra.paging.PagedConfig, arg2: java.lang.String, arg3: kotlin.jvm.functions.Function1, arg4: kotlin.jvm.functions.Function1, arg5: kotlin.jvm.functions.Function0, arg6: kotlin.jvm.functions.Function2, arg7: kotlin.jvm.functions.Function4, arg8: com.linkedin.android.feed.framework.metrics.FeedMetricsConfig, arg9: int |  |
| [onTrackImpressionForCustomEndpoint](#805dd86a39a6de4e) | arg0: com.linkedin.android.litrackinglib.viewport.ImpressionData, arg1: android.view.View, arg2: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder |  |
| [trackWithNullableView](#90de5d4b7391eba0) | arg0: android.view.View, arg1: com.linkedin.android.feed.framework.tracking.FeedTrackingDataModel, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.gen.avro2pegasus.events.common.ActionCategory, arg5: java.lang.String | inSessionRelevanceVoyagerFeedDashClientSignal.4798d0f0b4813e4787c167a76e2336ec |
| [newInstance](#4213b3dd82b0aaef) | arg0: com.linkedin.android.infra.CachedModelStore, arg1: com.linkedin.android.datamanager.CacheRepository, arg2: com.linkedin.android.feed.framework.tracking.FeedActionEventTracker, arg3: com.linkedin.android.feed.framework.plugin.linkedinvideo.FeedCommonLinkedInVideoClickListeners, arg4: com.linkedin.android.feed.framework.action.clicklistener.detailpage.UpdateDetailPageClickListenerCreator, arg5: com.linkedin.android.feed.framework.core.image.FeedImageViewModelUtils, arg6: com.linkedin.android.feed.framework.core.text.FeedTextViewModelUtils, arg7: com.linkedin.android.infra.network.I18NManager, arg8: com.linkedin.android.feed.framework.action.savestate.FeedSaveStateUtil, arg9: com.linkedin.android.litrackinglib.metric.Tracker, arg10: com.linkedin.android.feed.framework.action.url.FeedUrlClickListenerFactory, arg11: com.linkedin.android.infra.lix.LixHelper, arg12: com.linkedin.android.feed.framework.action.updateattachment.SponsoredUpdateAttachmentUtils, arg13: com.linkedin.android.feed.framework.presenter.component.entity.FeedEntityViewPortHandler$Factory, arg14: com.linkedin.android.media.framework.MediaCachedLix |  |
| [newInstance](#281d4814ef8e87f5) | arg0: com.linkedin.android.infra.CachedModelStore, arg1: com.linkedin.android.datamanager.CacheRepository, arg2: com.linkedin.android.feed.framework.tracking.FeedActionEventTracker, arg3: com.linkedin.android.feed.framework.plugin.live.FeedCommonLiveVideoClickListeners, arg4: com.linkedin.android.promo.LegoTracker, arg5: com.linkedin.android.litrackinglib.metric.Tracker, arg6: com.linkedin.android.feed.framework.action.url.FeedUrlClickListenerFactory, arg7: com.linkedin.android.feed.framework.plugin.linkedinvideo.caption.FeedVideoCaptionClickListenerHelper, arg8: com.linkedin.android.infra.lix.LixHelper, arg9: com.linkedin.android.media.framework.MediaCachedLix |  |
| [create](#296e740a18d2c84b) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentViewModel |  |
| [onLeaveViewPort](#4eb0b552dc4dfdbb) | arg0: int, arg1: android.view.View | inSessionRelevanceVoyagerFeedDashClientSignal.8c8e637b84ff29e4b7eaa9a49072616c |
| [getNoOp](#305b1244149f2829) |  |  |
| [toPresenter](#02894ab0570828ca) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.metadata.UpdateMetadata, arg3: com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.carousel.CarouselContent |  |
| [toPresenter](#afc02990b93f991a) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg2: com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig, arg3: int |  |
| [toPresenters](#cc3fd763f2fa91c0) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.FeedComponent, arg3: com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig, arg4: com.google.firebase.messaging.GmsRpc |  |
| [toPresenters](#764b4aec756607c1) | arg0: com.linkedin.android.feed.framework.presentercreator.update.UpdateContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.announcement.AnnouncementComponent |  |
| [toPresenter$default](#ce359cd553d0ec68) | arg0: com.linkedin.android.feed.framework.transformer.component.button.FeedButtonComponentTransformer, arg1: com.linkedin.android.feed.framework.core.FeedRenderContext, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.metadata.UpdateMetadata, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.button.ButtonComponent |  |
| [toPresenters](#3a830da8b498cb1c) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.commentary.CommentaryComponent, arg3: com.linkedin.android.feed.framework.transformer.BuilderModifier, arg4: com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig |  |
| [toPresenter](#f7b0b11b75d831e8) | arg0: com.linkedin.android.feed.framework.presentercreator.update.UpdateContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.component.interstitial.InterstitialComponent |  |
| [toPresenter](#a401215dd8841e4f) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.miniupdate.MiniUpdate, arg2: com.linkedin.android.feed.framework.transformer.miniupdate.MiniUpdateTransformationConfig |  |
| [<init>](#741e72145a3e413b) |  |  |
| [build](#1cc2e63eb188efe6) |  |  |
| [onClick](#d0d4ec7e0b7da396) | arg0: android.content.DialogInterface, arg1: int |  |
| [onClick](#b419eeb3cb592dd8) | arg0: android.view.View | voyagerFeedDashUpdateFeedback.0ba2e6ad3c3dcf230571fc1f243671f2 |
| [<clinit>](#acc150f2abf224db) |  |  |
| [<clinit>](#8e90a1561a7925a5) |  |  |
| [toPresenter](#0cbd1e58beaf3baa) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.Update |  |
| [<init>](#65fb0750901ac4c3) |  |  |
| [build](#950418befa344ba4) |  |  |
| [logRequest](#8509822259cb4551) | arg0: java.util.List, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.infra.graphql.GraphQLUtil |  |
| [<clinit>](#8f87b49c08a1450e) |  |  |
| [getDataBinder](#8a5527017442292a) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#5ea91b521b430186) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |
| [<clinit>](#4b67cd4884c74597) |  |  |
| [getDataBinder](#86b7436910b5f95f) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [fetchFeedOccasionWithOccasionType](#39aed32245b60bd8) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.contentcreation.OccasionType, arg1: java.lang.Boolean, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.pegasus.gen.common.Urn |  |
| [writeOccasionToCache](#7625d8774541ca92) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.contentcreation.Occasion, arg1: java.lang.String |  |
| [onLoadWithArgument](#406d73bf81b63ee8) | arg0: java.lang.Object |  |
| [onChanged](#68e70f4fb1f6137b) | arg0: java.lang.Object |  |
| [postCelebration](#66c4378f773e7bb3) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.contentcreation.CelebrationForCreate$Builder, arg1: androidx.lifecycle.MutableLiveData |  |
| [invoke](#64936a932a740e91) | arg0: java.lang.Object |  |
| [onClick](#6bb0ea7bfa134126) | arg0: android.view.View |  |
| [provideFeedDevSettings](#f026e80492a53901) | arg0: com.linkedin.android.infra.navigation.NavigationController, arg1: com.linkedin.consistency.ConsistencyManager, arg2: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg3: com.linkedin.android.lixclient.LixManager, arg4: com.linkedin.android.lixclient.GuestLixManager, arg5: com.linkedin.android.networking.cookies.LinkedInHttpCookieManager, arg6: com.linkedin.android.networking.NetworkClient, arg7: com.linkedin.android.networking.interfaces.RequestFactory, arg8: com.linkedin.android.infra.navigation.FragmentCreator, arg9: com.linkedin.android.feed.framework.RefreshFeedManager, arg10: java.util.Map |  |
| [onClick](#e0e9f93793884c77) | arg0: android.view.View |  |
| [forceAd](#26bf1b674fc02096) | arg0: java.lang.String, arg1: java.lang.String |  |
| [onViewCreated](#dd2db7edf91de9a0) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<clinit>](#f3685a0bbb4d238b) |  | voyagerFeedDashCelebration.88d2a02cf5650c2f889c7f1bb0ff5adb, voyagerFeedDashMainFeed.8a3a2fc70646e2b7462e79e23cee3935, voyagerFeedDashOccasions.32a5bb34a46dcdc33497167f9a0430e6, voyagerFeedDashOccasions.5065ed901554a497dbf5e30a9a0b67e3, voyagerFeedDashReshareFeed.c6dc244474158ca593b5307ac004260c, voyagerFeedDashUpdatesDebug.24281045f7c0441ca7c8a62cc4e4dd73, voyagerFeedDashUpdatesDebug.df0956a05c5319f71df896da143217b2 |
| [<init>](#b035b107edb5d8e5) |  |  |
| [feedDashOccasionsByFindOccasion](#054d8b3319225e09) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.contentcreation.OccasionType, arg1: java.lang.Boolean, arg2: java.lang.String | voyagerFeedDashOccasions.5065ed901554a497dbf5e30a9a0b67e3 |
| [getDataManagerRequest](#8db6b8aa055aa29b) |  | JOBS_DASH_POST_APPLY_PSQ_SUBMISSION |
| [onClick](#a5d404a358f202ff) | arg0: android.view.View |  |
| [onStartedDisplayingNewFeed](#00f79071f86c9f1e) | arg0: com.linkedin.android.architecture.data.StoreType |  |
| [showErrorView$2](#3eb70acd37850773) | arg0: java.lang.Throwable |  |
| [newTransformationConfig](#a531b2b3f588e214) | arg0: com.linkedin.android.feed.framework.core.FeedRenderContext, arg1: com.linkedin.android.feed.framework.update.UpdateViewDataProvider, arg2: com.linkedin.android.architecture.feature.FeatureViewModel |  |
| [createGraphQLRequest](#991d05c277901d39) | arg0: int, arg1: int, arg2: java.lang.String, arg3: com.linkedin.android.feed.pages.main.highlightedupdate.MainFeedHighlightedUpdateManager, arg4: kotlin.jvm.functions.Function1 | voyagerFeedDashMainFeed.8a3a2fc70646e2b7462e79e23cee3935 |
| [createUpdatesRepositoryConfig$default](#d77e51a7f518ba0d) | arg0: com.linkedin.android.feed.pages.main.MainFeedUpdatesConfigFactory, arg1: com.linkedin.android.feed.pages.main.highlightedupdate.MainFeedHighlightedUpdateManager, arg2: com.linkedin.android.feed.pages.main.MainFeedUpdatesFeature$$ExternalSyntheticLambda2, arg3: int |  |
| [onLoadingFinished](#eebef2b88aba5f71) | arg0: boolean |  |
| [legoCoolOff](#bbe04f1dd85f77b8) | arg0: com.linkedin.android.infra.compose.PresenterContentKt$$ExternalSyntheticLambda5 |  |
| [fetchRateTheAppContextLiveData](#4456747f1b793c4a) |  | voyagerNotificationsDashRateTheAppContext.26590a5dc8a3e87f595e33b980799233 |
| [provideUpdate](#b200e9da8f4fcc87) | arg0: androidx.lifecycle.MutableLiveData |  |
| [invoke](#175d13dc172d8bb7) | arg0: java.lang.Object |  |
| [<init>](#7c4da0f44349339f) | arg0: com.linkedin.android.feed.pages.graphql.FeedPagesGraphQLClient, arg1: com.linkedin.android.infra.feature.NavigationResponseStore, arg2: com.linkedin.android.feed.framework.repo.updates.UpdatesRepositoryConfigFactory, arg3: com.linkedin.android.feed.framework.BaseUpdatesFeatureDependencies, arg4: com.linkedin.android.feed.framework.repo.updates.UpdatesRepository$Factory, arg5: com.linkedin.android.feed.framework.update.UpdateItemTransformer$Factory |  |
| [createGraphQLRequest](#3cd5c257c5561396) | arg0: int, arg1: int | voyagerFeedDashUpdatesDebug.24281045f7c0441ca7c8a62cc4e4dd73, voyagerFeedDashUpdatesDebug.df0956a05c5319f71df896da143217b2 |
| [invoke](#ec4fd397811ee92b) | arg0: java.lang.Object |  |
| [<init>](#d5b66cf7137d57c8) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.repost.Repost, arg2: androidx.collection.ArrayMap, arg3: com.linkedin.android.feed.pages.repost.RepostRepository, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#79c592624b529652) |  | FEED_REPOSTS |
| [onChanged](#6f92a025ce9bb080) | arg0: java.lang.Object |  |
| [increaseRepostCountAndUpdateConsistency](#b7c8847c4fb8b638) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.SocialActivityCounts |  |
| [publishRepost](#f552ee158a7ec062) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn |  |
| [createGraphQLRequest](#675a81296fe9cadd) | arg0: int, arg1: int, arg2: java.lang.String | voyagerFeedDashReshareFeed.c6dc244474158ca593b5307ac004260c |
| [<clinit>](#102937a67bdccda7) |  |  |
| [getDataBinder](#55618376eb0dc2ee) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [onCreateView](#cc4026a7c97932ec) | arg0: android.view.LayoutInflater, arg1: android.view.ViewGroup, arg2: android.os.Bundle |  |
| [RequestFocusOnWindowFocus](#07cd380b42b809c2) | arg0: androidx.compose.ui.focus.FocusRequester, arg1: androidx.compose.runtime.Composer, arg2: int |  |
| [HandleFullyVisibleHoldToConfirm](#aac2bd0f955c7641) | arg0: com.linkedin.android.feed.sdui.components.reactionbutton.ReactionMenuItemState, arg1: com.linkedin.android.feed.sdui.components.reactionbutton.ReactionItemSelectionState, arg2: boolean, arg3: com.linkedin.android.feed.sdui.components.reactionbutton.ChargeAnimationConfig, arg4: kotlin.jvm.functions.Function0, arg5: androidx.compose.runtime.Composer, arg6: int |  |
| [ReactionMenuItem](#8f317f467ae5492d) | arg0: com.linkedin.android.feed.sdui.components.reactionbutton.ReactionMenuItemState, arg1: com.linkedin.sdui.viewdata.image.ImageAssetViewData, arg2: java.lang.String, arg3: com.linkedin.android.infra.sdui.tracking.UiTrackingInfo, arg4: androidx.compose.ui.Modifier, arg5: com.linkedin.sdui.viewdata.feed.reactionbutton.ChargeTriggerPropertiesViewData, arg6: kotlin.jvm.functions.Function0, arg7: com.linkedin.sdui.viewdata.feed.reactionbutton.ReactionMenuItemAnimationOverlayViewData, arg8: kotlin.jvm.functions.Function1, arg9: androidx.compose.runtime.Composer, arg10: int |  |
| [onGIE](#6c4cf6d6953c7d32) | arg0: com.linkedin.android.litrackingcompose.ui.ViewNameHierarchyNode, arg1: com.linkedin.android.litrackinglib.viewport.ImpressionData |  |
| [provideFeedFrameworkGraphQLClient](#c48eae20fa155a81) | arg0: com.linkedin.android.infra.graphql.GraphQLUtil |  |

<a id="9def38a1265c6180"></a>

## onCreate

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/BaseFeedFragment;->onCreate(Landroid/os/Bundle;)V
```


<a id="81c19e4d85c49dc2"></a>

## provideAdditionalAttachments

DEX: `classes3.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/feed/framework/BaseFeedFragment;->provideAdditionalAttachments()Ljava/util/Map;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata$Builder;`. See the model inventory for field types.

<a id="7ba2829e28ad436b"></a>

## refreshFeed

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/BaseFeedFragment;->refreshFeed()V
```


<a id="0e2b43cb9a8c6f8f"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/feed/framework/BaseUpdatesFeature$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoUseCase;`. See the model inventory for field types.

<a id="a86bcbe69a75bab5"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/feed/framework/StreamingTransformations$1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="4f21a959517a895f"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/UpdatesFinder$Companion;-><clinit>()V
```


<a id="63dc679d4528642b"></a>

## newInstance

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.action.updateattachment.FeedUpdateAttachmentManager`.

```text
Lcom/linkedin/android/feed/framework/UpdatesStateChangeManager_Factory;->newInstance(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/datamanager/CacheRepository;Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;)Lcom/linkedin/android/feed/framework/action/updateattachment/FeedUpdateAttachmentManager;
```


<a id="5b27d9199a0de96d"></a>

## newInstance

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.action.updateaction.UpdateControlsTransformer`.

```text
Lcom/linkedin/android/feed/framework/UpdatesStateChangeManager_Factory;->newInstance(Lcom/linkedin/android/infra/navigation/DialogFragmentProvider;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/feed/framework/tracking/FeedActionEventTracker;Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/feed/framework/UpdatesStateChangeManager;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/datamanager/CacheRepository;Lcom/linkedin/android/feed/framework/action/clicklistener/FeedCommonUpdateClickListeners;Lcom/linkedin/android/infra/shared/BannerUtil;Lcom/linkedin/android/feed/framework/tracking/FeedAccessoryImpressionEventHandler$Factory;Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;Lcom/linkedin/android/promo/LegoTracker;)Lcom/linkedin/android/feed/framework/action/updateaction/UpdateControlsTransformer;
```


<a id="6ef668b317059980"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/ToggleActionRequester$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="5e531da758051703"></a>

## toggleNetworkOff

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/ToggleActionRequester;->toggleNetworkOff(Ljava/util/Map;)V
```


<a id="3ae0a7eff3f12bf7"></a>

## toggleNetworkOn

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/ToggleActionRequester;->toggleNetworkOn(Ljava/util/Map;)V
```


<a id="93f08383746f26bd"></a>

## newWhatsAppActionClickListener

DEX: `classes3.dex`. Return: `com.linkedin.android.conversations.votesdetail.PollVotePresenter$1`.

```text
Lcom/linkedin/android/feed/framework/action/clicklistener/FeedCommonUpdateClickListeners;->newWhatsAppActionClickListener(Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;Ljava/lang/String;)Lcom/linkedin/android/conversations/votesdetail/PollVotePresenter$1;
```


<a id="f7f1e15f4594c3fc"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/connect/FeedConnectActionClickListener;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionModel;`, `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/CompanyFollowingTrackingContextModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/FollowAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`. See the model inventory for field types.

<a id="7f4dbcc409e220f2"></a>

## getToggleActionRequester

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.action.ToggleActionRequester`.

```text
Lcom/linkedin/android/feed/framework/action/featureaction/FeatureActionManager;->getToggleActionRequester(Lcom/linkedin/data/lite/DataTemplate;Lcom/bitmovin/analytics/DefaultCollector;)Lcom/linkedin/android/feed/framework/action/ToggleActionRequester;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `urnsToFeature` | `register:v10` | Unknown |
| `urnsToRemove` | `register:v10` | Unknown |

Persisted queries: `voyagerIdentityDashProfileFeaturedItemCards.25ab06aa2fb895476d8581af39591882`, `voyagerIdentityDashProfileFeaturedItemCards.6d79afddc3a7eb4b6e5ec358fd055fb2`.
Response fields: `doFeatureContentIdentityDashProfileFeaturedItemCards`, `doUnfeatureContentIdentityDashProfileFeaturedItemCards`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/feature/FeatureAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="3880951aba4f36c9"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="86c70a3e69f80f92"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/shared/BannerUtil;Lcom/linkedin/android/infra/accessibility/AccessibilityAnnouncer;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/CompanyFollowingTrackingContextModule;ZLcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/litrackinglib/metric/Tracker;)V
```

Central routes: `FEED_FOLLOWING_STATES_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingType;`. See the model inventory for field types.

<a id="92ed95ae694c19a3"></a>

## toggleNetworkOff

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;->toggleNetworkOff(Ljava/util/Map;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;`. See the model inventory for field types.

<a id="13d6762b398fccba"></a>

## toggleNetworkOn

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;->toggleNetworkOn(Ljava/util/Map;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/CompanyFollowingTrackingContextModule;`. See the model inventory for field types.

<a id="4b677a2c2b243c35"></a>

## toggleUiOff

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;->toggleUiOff()V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingType;`. See the model inventory for field types.

<a id="38b6670ebd9df7ff"></a>

## toggleUiOn

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;->toggleUiOn()V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/follow/FollowToggleRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingType;`. See the model inventory for field types.

<a id="2816dcb335562b2d"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/hidepost/FeedHidePostClickListener;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/hidepost/FeedHidePostClickListener;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/HidePostAction;`. See the model inventory for field types.

<a id="4ab5f9953f7bf32e"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/hidepost/FeedHidePostUndoClickListener;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/hidepost/FeedHidePostUndoClickListener;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TranslatedTextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TranslatedTextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/commentary/CommentaryComponent;`. See the model inventory for field types.

<a id="bd8ef2b21c3663f3"></a>

## onProceed

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/reaction/ReactionManager$1;->onProceed(Ljava/lang/Integer;Ljava/lang/String;)V
```


<a id="19389013a5a0db51"></a>

## hasGraphQLErrors

DEX: `classes3.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/feed/framework/action/reaction/SocialActivityCountsReactionRequester;->hasGraphQLErrors(Lcom/linkedin/android/datamanager/DataStoreResponse;)Z
```


<a id="2ca2da06ef2c1b71"></a>

## requestFinished

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/reaction/SocialActivityCountsReactionRequester;->requestFinished(Lcom/linkedin/android/datamanager/DataStoreResponse;ZILjava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;Ljava/lang/Long;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/sensors/CounterMetric;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/reaction/SocialActivityCountsReactionRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Link;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/help/linkedin/answer/85598`, `/help/linkedin/answer/85772`.

<a id="11411299923b9ca2"></a>

## updateNetworkState

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/reaction/SocialActivityCountsReactionRequester;->updateNetworkState(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;Ljava/lang/Long;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `newReactionType` | `register:v2` | Unknown |
| `entity` | `register:v0` | Unknown |
| `tscpUrl` | `register:v5` | Unknown |

Persisted queries: `voyagerSocialDashReactions.315cef4773de8e3a0ddad7655cc1685f`, `voyagerSocialDashReactions.846a42c007e6a1741763e9f23956ea0b`, `voyagerSocialDashReactions.fd68eadaf15da416b0d839e21399b763`.
Response fields: `createSocialDashReactions`, `doDeleteReactionSocialDashReactions`, `doUpdateReactionSocialDashReactions`.
Model declarations: `Lcom/linkedin/android/feed/framework/action/reaction/SocialActivityCountsReactionRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/ReactionForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredMetadata;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="08c692281aa7fe5b"></a>

## updateUiState

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/reaction/SocialActivityCountsReactionRequester;->updateUiState(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;Ljava/lang/Long;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/reaction/SocialActivityCountsReactionRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Reaction$Builder;`. See the model inventory for field types.

<a id="cc277c21c4b0d1b2"></a>

## refresh

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/refresh/UpdateRefreshManager;->refresh(ILcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```


<a id="c191fc3fc46bc8ee"></a>

## getSaveStateRequester

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/feed/framework/action/savestate/SaveStateManager;->getSaveStateRequester(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;Z)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `build(register:v0)` | Unknown |

Persisted queries: `voyagerFeedDashSaveStates.26886775a6d430481be84c4ca2eb1a5f`.
Response fields: `updateFeedDashSaveStates`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveStateForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveStateForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="bf4b8bd7489faaf6"></a>

## getToggleActionRequester

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.action.ToggleActionRequester`.

```text
Lcom/linkedin/android/feed/framework/action/savestate/SaveStateManager;->getToggleActionRequester(Lcom/linkedin/data/lite/DataTemplate;Lcom/bitmovin/analytics/DefaultCollector;)Lcom/linkedin/android/feed/framework/action/ToggleActionRequester;
```


<a id="e9de2c0a763c0401"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/savestate/SaveStateToggleRequester;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/feed/framework/action/savestate/SaveStateBannerProvider;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`. See the model inventory for field types.

<a id="dcae2ab8188a5be1"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/savestate/SaveStateToggleRequester;-><init>(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/feature/FeatureAction;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/feed/framework/action/featureaction/FeatureActionBannerProvider;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/feature/FeatureAction;`. See the model inventory for field types.

<a id="3ff2265a6b39f165"></a>

## toggleUiOff

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/savestate/SaveStateToggleRequester;->toggleUiOff()V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/feature/FeatureAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/feature/FeatureAction;`. See the model inventory for field types.

<a id="55fcf02256ffe1f3"></a>

## toggleUiOn

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/savestate/SaveStateToggleRequester;->toggleUiOn()V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/feature/FeatureAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/feature/FeatureAction;`. See the model inventory for field types.

<a id="2a2bc8574fbe6d3d"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/subscribe/SubscribeAutoFollowToggleRequester;-><init>(Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/SubscribeAction;Lcom/linkedin/android/feed/framework/action/subscribe/SubscribeAutoFollowBannerProvider;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/SubscribeAction;`. See the model inventory for field types.

<a id="f7a2bb3e75896de1"></a>

## toggleNetworkOn

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/subscribe/SubscribeAutoFollowToggleRequester;->toggleNetworkOn(Ljava/util/Map;)V
```


<a id="da24d32a619e9646"></a>

## toggleUi

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/subscribe/SubscribeAutoFollowToggleRequester;->toggleUi(Z)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/subscribe/SubscribeAutoFollowToggleRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/SubscribeAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/SubscribeAction;`. See the model inventory for field types.

<a id="4e21108c426dee5b"></a>

## getToggleActionRequester

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.action.ToggleActionRequester`.

```text
Lcom/linkedin/android/feed/framework/action/subscribe/SubscribeManager;->getToggleActionRequester(Lcom/linkedin/data/lite/DataTemplate;Lcom/bitmovin/analytics/DefaultCollector;)Lcom/linkedin/android/feed/framework/action/ToggleActionRequester;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `contentSeriesUrn` | `valueOf(register:v1)` | Unknown |
| `subscribeActionUrn` | `valueOf(register:v13)` | Unknown |

Persisted queries: `voyagerPublishingDashSeriesSubscribers.6a709bc66caf46ce7344485992bde5ba`, `voyagerPublishingDashSeriesSubscribers.9c6c4999b7fad19b16bfe31a803959e9`.
Response fields: `doSubscribeSeriesPublishingDashSeriesSubscribers`, `doUnsubscribePublishingDashSeriesSubscribers`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/SubscribeAction;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="b5791dbd57179448"></a>

## fetchTranslation

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/translation/TranslationRequester;->fetchTranslation(Lcom/linkedin/android/pegasus/gen/common/Urn;Landroidx/databinding/ObservableField;Ljava/util/Map;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `urn` | `toString(parameter:arg0)` | Unknown |

Persisted queries: `voyagerFeedDashDynamicTranslations.21d67cc823b4a45d607f870bd7a84269`.
Response fields: `feedDashDynamicTranslationsById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TranslatedTextViewModel;`. See the model inventory for field types.

<a id="b5c0ba1a01dcdc88"></a>

## handleEnableDisableCommentAction

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/EnableDisableCommentsPublisher;->handleEnableDisableCommentAction(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;Landroidx/collection/ArrayMap;Z)V
```

Central routes: `FEED_SOCIAL`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions$Builder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="843175161724b8a1"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionHandler$$ExternalSyntheticLambda1;->onClick(Landroid/content/DialogInterface;I)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `updateUrn` | `toString(field:Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionHandler$$ExternalSyntheticLambda1;->f$3 Lcom/linkedin/android/pegasus/gen/common/Urn;)` | Unknown |

Persisted queries: `voyagerContentcreationDashShares.30bc852fbcf60ffd4dfaf428ac2ccfd1`.
Response fields: `doDeleteUpdateContentcreationDashShares`.
Model declarations: `Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionHandler$$ExternalSyntheticLambda1;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="b911119dabbf72d9"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionHandler$$ExternalSyntheticLambda9;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/guide/GuideQueryContextForInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/Game;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameStoredRecord;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/PersonalStats;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="d1ee10c0e6a0bcc3"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionHandler$1;->onClick(Landroid/content/DialogInterface;I)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionHandler$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembership;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupMembershipActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`. See the model inventory for field types.

<a id="9cec1b92d6fff214"></a>

## publishActionToServer

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionPublisher;->publishActionToServer(Landroidx/collection/ArrayMap;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;)V
```


<a id="bc4807818310ff01"></a>

## publishFeedbackAction

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionPublisher;->publishFeedbackAction(Landroidx/collection/ArrayMap;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/AssociatedSettingType;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `updateUrn` | `toString(parameter:arg1)` | Unknown |
| `associatedSettingType` | `register:v6` | Unknown |

Persisted queries: `voyagerFeedDashUpdateFeedback.46392e3c45b16ecca40508fabcb2b9ab`.
Response fields: `doFeedbackFeedDashUpdateFeedback`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="ec526f7c339c5071"></a>

## publishRemoveConnectionAction

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionPublisher;->publishRemoveConnectionAction(Lcom/linkedin/android/pegasus/gen/common/Urn;Landroidx/collection/ArrayMap;Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;)V
```

Central routes: `MY_NETWORK_CONNECT_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="d506608b5ea3e64e"></a>

## publishUndoFeedbackAction

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionPublisher;->publishUndoFeedbackAction(Landroidx/collection/ArrayMap;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `updateUrn` | `toString(parameter:arg1)` | Unknown |

Persisted queries: `voyagerFeedDashUpdateFeedback.27ec6f4a27da65e6f4a9338f8195f37d`.
Response fields: `doUndoFeedbackFeedDashUpdateFeedback`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="32c2077f818148fb"></a>

## toUpdateControlsModel

DEX: `classes3.dex`. Return: `com.google.firebase.messaging.GmsRpc`.

```text
Lcom/linkedin/android/feed/framework/action/updateaction/UpdateControlsTransformer;->toUpdateControlsModel(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;)Lcom/google/firebase/messaging/GmsRpc;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `hidePostActionUrn` | `toString(register:v5)` | Unknown |

Persisted queries: `voyagerFeedDashHidePostAction.b154114f4a31bfa43421eadcd29a889c`.
Response fields: `feedDashHidePostActionById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/coachaction/CoachAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/HidePostAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/HidePostActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`. See the model inventory for field types.

<a id="43867534e1239b34"></a>

## fetchRelatedItems

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/action/updateattachment/FeedUpdateAttachmentManager;->fetchRelatedItems(Lcom/linkedin/android/feed/framework/action/updateattachment/UpdateAttachmentContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TriggerAction;Ljava/util/List;Ljava/util/Map;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `actionType` | `register:v8` | Unknown |
| `attachmentUrn` | `toString(register:v0)` | Unknown |
| `relatedUrns` | `register:v9` | Unknown |
| `sourceTrackingId` | `register:v1` | Unknown |
| `updateEntityUrn` | `register:v7` | Unknown |

Persisted queries: `voyagerFeedDashAttachments.3ce2dc07840e79bc38b1f62a2c6df61a`.
Response fields: `feedDashAttachmentsByRelated`.
Model declarations: `Lcom/linkedin/android/feed/framework/action/updateattachment/UpdateAttachmentContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/content/UpdateAttachment$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/content/UpdateAttachment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="5620387b527baf5d"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/core/text/spans/CompanyClickableSpan;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/core/text/spans/CompanyClickableSpan;`, `Lcom/linkedin/android/pegasus/gen/voyager/entities/shared/MiniCompany;`. See the model inventory for field types.

<a id="59f2aecae0576c97"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;-><clinit>()V
```

Persisted queries: `inSessionRelevanceVoyagerFeedDashClientSignal.4798d0f0b4813e4787c167a76e2336ec`, `inSessionRelevanceVoyagerFeedDashClientSignal.8c8e637b84ff29e4b7eaa9a49072616c`, `voyagerContentcreationDashShares.30bc852fbcf60ffd4dfaf428ac2ccfd1`, `voyagerContentcreationDashShares.5ac0f705581f8b9527f322871a03ee3d`, `voyagerFeedDashAttachments.3ce2dc07840e79bc38b1f62a2c6df61a`, `voyagerFeedDashDynamicTranslations.21d67cc823b4a45d607f870bd7a84269`, `voyagerFeedDashDynamicTranslations.d92db237590abf182ae5828483a91878`, `voyagerFeedDashFrameworksMiniUpdates.2788989bfbf2f445319182f99b47b6cc`, `voyagerFeedDashHidePostAction.b154114f4a31bfa43421eadcd29a889c`, `voyagerFeedDashPagesPostCollaborations.7016759cb45780057fa096312c14c01f`, `voyagerFeedDashPollsPollSummary.9f5c37df61238b0a4ad9240c9755f8f3`, `voyagerFeedDashPremiumSuperLikeStatus.ebbbd4b93e09d40cefe2cde0abf5686f`, `voyagerFeedDashSaveStates.26886775a6d430481be84c4ca2eb1a5f`, `voyagerFeedDashShortlinks.7c68ec2eafc72c59ee26e755b898d92b`, `voyagerFeedDashSponsoredUpdates.2473d31bee24c35806f3d5406e6541d3`, `voyagerFeedDashUpdateActions.c9574c080d218a23f81b0d0834fd1883`, `voyagerFeedDashUpdateFeedback.0ba2e6ad3c3dcf230571fc1f243671f2`, `voyagerFeedDashUpdateFeedback.27ec6f4a27da65e6f4a9338f8195f37d`, `voyagerFeedDashUpdateFeedback.46392e3c45b16ecca40508fabcb2b9ab`, `voyagerFeedDashUpdateFeedback.faab92b02f4997ea604d1525fcf2d71f`, `voyagerFeedDashUpdates.152c36e5ad20eff1c3b69531d534db32`, `voyagerFeedDashUpdates.5f0daf4e88c68281f1fac9d328bc386e`, `voyagerFeedDashUpdates.bc35bc99d3bb62264f560bcda721b46a`, `voyagerIdentityDashProfileFeaturedItemCards.25ab06aa2fb895476d8581af39591882`, `voyagerIdentityDashProfileFeaturedItemCards.6d79afddc3a7eb4b6e5ec358fd055fb2`, `voyagerPublishingDashSeriesSubscribers.6a709bc66caf46ce7344485992bde5ba`, `voyagerPublishingDashSeriesSubscribers.9c6c4999b7fad19b16bfe31a803959e9`, `voyagerSocialDashPollVotes.18f0169be6e57dced8206bf3465ed5fc`, `voyagerSocialDashPollVotes.3f3a224fe4f900d90add90c8095a4eb7`, `voyagerSocialDashPollVotes.686cdba82be7dc6f851fea7ab0a963d8`, `voyagerSocialDashReactions.315cef4773de8e3a0ddad7655cc1685f`, `voyagerSocialDashReactions.846a42c007e6a1741763e9f23956ea0b`, `voyagerSocialDashReactions.fd68eadaf15da416b0d839e21399b763`.

<a id="5bba7c4c3de8aff2"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;-><init>()V
```


<a id="1d274c5e17414e4a"></a>

## feedSingleUpdateByBackendUrnOrNss

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;->feedSingleUpdateByBackendUrnOrNss(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SponsoredContentViewContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/UpdateDetailEntryPoint;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `urnOrNss` | `parameter:arg0` | Unknown |
| `trackingId` | `register:v5` | Unknown |
| `organizationActorUrn` | `register:v6` | Unknown |
| `viewContext` | `register:v7` | Unknown |
| `updateDetailEntryPoint` | `register:v8` | Unknown |
| `commentsCount` | `register:v0` | Unknown |
| `likesCount` | `register:v0` | Unknown |
| `moduleKey` | `register:v9` | Unknown |

Persisted queries: `voyagerFeedDashUpdates.5f0daf4e88c68281f1fac9d328bc386e`.
Response fields: `feedDashUpdatesByBackendUrnOrNss`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="2df5245b310d0d10"></a>

## feedUpdateById

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;->feedUpdateById(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `updateUrn` | `parameter:arg0` | Unknown |
| `trackingId` | `register:v5` | Unknown |
| `organizationActorUrn` | `register:v6` | Unknown |
| `commentsCount` | `register:v0` | Unknown |
| `likesCount` | `register:v0` | Unknown |
| `moduleKey` | `register:v7` | Unknown |

Persisted queries: `voyagerFeedDashUpdates.152c36e5ad20eff1c3b69531d534db32`.
Response fields: `feedDashUpdatesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="4a1d181d4a6d87ef"></a>

## fetchPollSummaryByPollSummaryUrn

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;->fetchPollSummaryByPollSummaryUrn(Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `pollSummaryUrn` | `parameter:arg0` | Unknown |
| `organizationActorUrn` | `register:v4` | Unknown |

Persisted queries: `voyagerFeedDashPollsPollSummary.9f5c37df61238b0a4ad9240c9755f8f3`.
Response fields: `feedDashPollsPollSummaryByPollSummaryUrn`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollSummary;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3754bc50790f176d"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/page/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="4f50fb21e322ac93"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/feed/framework/page/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="cf99f33bc0c62f6e"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/comment/commentary/FeedCommentSeeInlineTranslationOnClickListener;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/plugin/comment/commentary/FeedCommentSeeInlineTranslationOnClickListener;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TranslatedTextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TranslatedTextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Comment;`. See the model inventory for field types.

<a id="70fd4f6c96295725"></a>

## doBuild

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.presenter.component.FeedComponentPresenter`.

```text
Lcom/linkedin/android/feed/framework/plugin/document/FeedDocumentPresenter$Builder;->doBuild()Lcom/linkedin/android/feed/framework/presenter/component/FeedComponentPresenter;
```

Model declarations: `Lcom/linkedin/android/feed/framework/plugin/document/FeedDocumentPresenter$Builder;`. See the model inventory for field types.

<a id="e5ce69676f0e92fa"></a>

## bindDocument

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/document/FeedDocumentPresenter;->bindDocument(Lcom/linkedin/android/feed/framework/view/plugin/databinding/FeedDocumentPresenterBinding;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/plugin/document/FeedDocumentPresenter;`. See the model inventory for field types.

<a id="e859ba7eb67f84b4"></a>

## toFeedDocumentPresenter

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.plugin.document.FeedDocumentPresenter$Builder`.

```text
Lcom/linkedin/android/feed/framework/plugin/document/FeedDocumentTransformerHelper;->toFeedDocumentPresenter(Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;Lcom/linkedin/android/documentviewer/core/DocumentAppendixContent;)Lcom/linkedin/android/feed/framework/plugin/document/FeedDocumentPresenter$Builder;
```

Model declarations: `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`. See the model inventory for field types.

<a id="eac522b871faa876"></a>

## handleVoteError

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/dynamicpoll/DynamicPollVoteManager;->handleVoteError(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/dynamicpolls/DynamicPollCurrentQuestion;Ljava/lang/Integer;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/dynamicpolls/DynamicPollCurrentQuestion;`. See the model inventory for field types.

<a id="6fd89435fe539813"></a>

## vote

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/dynamicpoll/DynamicPollVoteManager;->vote(Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/dynamicpolls/DynamicPollCurrentQuestion;)V
```

Central routes: `FEED_DASH_DYNAMIC_POLL_VOTES`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/dynamicpolls/DynamicPollCurrentQuestion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/dynamicpolls/DynamicPollCurrentQuestion;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="44936fa8cfb7ce44"></a>

## handleRecommendGroupPostAction

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/groupsactions/GroupsRecommendGroupPostActionPublisherImpl;->handleRecommendGroupPostAction(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/Urn;I)V
```


<a id="a583975cbb431bf8"></a>

## toPresenters

DEX: `classes3.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/feed/framework/plugin/leadgen/FeedLeadGenFormContentV2TransformerImpl;->toPresenters(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;)Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Link;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/button/ButtonComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/sponsored/LeadGenFormContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/leadgen/LeadGenGatedContent;`. See the model inventory for field types.

<a id="2d2e8d51c9df7226"></a>

## createBaseVideoClickListener

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.plugin.linkedinvideo.FeedUpdateLinkedInVideoV2OnClickListener`.

```text
Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/FeedCommonLinkedInVideoClickListeners;->createBaseVideoClickListener(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Ljava/lang/String;Lcom/linkedin/android/feed/framework/tracking/FeedTrackingDataModel;Ljava/util/Map;Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/VideoFetchConfig;Z)Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/FeedUpdateLinkedInVideoV2OnClickListener;
```


<a id="2316c9ae1406a04e"></a>

## createLinkedInVideoComponentClickListener

DEX: `classes3.dex`. Return: `com.linkedin.android.infra.ui.BaseOnClickListener`.

```text
Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/FeedCommonLinkedInVideoClickListeners;->createLinkedInVideoComponentClickListener(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LinkedInVideoComponent;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/VideoFetchConfig;)Lcom/linkedin/android/infra/ui/BaseOnClickListener;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LinkedInVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/DetailPageType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`. See the model inventory for field types.

<a id="18c36a25785144d9"></a>

## setup$1

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/FeedNativeVideoPresenter;->setup$1()V
```


<a id="c0a6824887215386"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/poll/PollActionUtils$2;->onClick(Landroid/view/View;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `pollOptionUrns` | `register:v3` | Unknown |

Central routes: `FEED_DASH_FEEDBACK_FORM`.
Persisted queries: `voyagerSocialDashPollVotes.18f0169be6e57dced8206bf3465ed5fc`.
Response fields: `doSubmitBatchVoteSocialDashPollVotes`.
Model declarations: `Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/CompanyFollowingTrackingContextModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/FeedbackOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/PollActionStatusResponse;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="fbb400729cbdd127"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/poll/PollManager$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/plugin/poll/PollManager$$ExternalSyntheticLambda0;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollSummary$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollSummary;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/PollActionStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/PollActionStatusResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="27653deae074c284"></a>

## performVote

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/poll/PollManager;->performVote(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollOption;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollSummary;IZLandroidx/databinding/ObservableBoolean;)V
```

Persisted queries: `voyagerSocialDashPollVotes.3f3a224fe4f900d90add90c8095a4eb7`, `voyagerSocialDashPollVotes.686cdba82be7dc6f851fea7ab0a963d8`.
Response fields: `doSubmitUnvoteSocialDashPollVotes`, `doSubmitVoteSocialDashPollVotes`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollOptionSummary;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollSummary;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/PollActionStatusResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="453d5954ea5267b9"></a>

## getToggleActionRequester

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.action.ToggleActionRequester`.

```text
Lcom/linkedin/android/feed/framework/plugin/scheduledlivecontent/AttendManager;->getToggleActionRequester(Lcom/linkedin/data/lite/DataTemplate;Lcom/bitmovin/analytics/DefaultCollector;)Lcom/linkedin/android/feed/framework/action/ToggleActionRequester;
```

Central routes: `SCHEDULED_CONTENT_DASH_VIEWER_STATE`.
Model declarations: `Lcom/linkedin/android/feed/framework/plugin/scheduledlivecontent/AttendManager;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerState;`. See the model inventory for field types.

<a id="7998514099954ae3"></a>

## toggleNetworkOn

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/scheduledlivecontent/ScheduledContentViewerStateToggleRequester;->toggleNetworkOn(Ljava/util/Map;)V
```


<a id="3caa8055f68831a0"></a>

## toggleUi$1

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/plugin/scheduledlivecontent/ScheduledContentViewerStateToggleRequester;->toggleUi$1(Z)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/plugin/scheduledlivecontent/ScheduledContentViewerStateToggleRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerStatus;`. See the model inventory for field types.

<a id="7181bff161da76d8"></a>

## updatePosition

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/presenter/update/overlay/imageoverlay/FeedUpdateImageOverlayView;->updatePosition(Lcom/linkedin/android/feed/framework/presenter/update/overlay/FeedUpdateOverlayModel;Landroidx/databinding/ViewDataBinding;Landroid/widget/FrameLayout;)V
```


<a id="9402b296cb086d04"></a>

## updatePosition

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/presenter/update/overlay/tooltip/FeedTooltipView;->updatePosition(Lcom/linkedin/android/feed/framework/presenter/update/overlay/FeedUpdateOverlayModel;Landroidx/databinding/ViewDataBinding;Landroid/widget/FrameLayout;)V
```


<a id="f6ee25fe8f7349d4"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/presentercreator/miniupdate/MiniUpdateComponentsTransformer;-><clinit>()V
```


<a id="bf811ba6472b24ed"></a>

## createUpdatePresenterBuilder

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.presenter.update.UpdatePresenter$Builder`.

```text
Lcom/linkedin/android/feed/framework/presentercreator/update/FeedUpdateTransformer;->createUpdatePresenterBuilder(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;Ljava/util/ArrayList;I)Lcom/linkedin/android/feed/framework/presenter/update/UpdatePresenter$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/aggregated/AggregatedContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/button/ButtonComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/coachprompt/CoachPromptComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/contextualheader/ContextualHeaderComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialCoverageType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateActionPosition;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/ShareAudience;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialUpdateType;`. See the model inventory for field types.

<a id="a19e0f3d3c41cdec"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateComponentsTransformer;-><clinit>()V
```


<a id="a11ea27c164117ca"></a>

## fetchSuperLikeStatus

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/feed/framework/repo/reaction/SuperLikeStatusRepository;->fetchSuperLikeStatus(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="035ddfe50303dadb"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository$fetchUpdate$1$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="b32068b19558ca5f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository$fetchUpdate$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;ILcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="33bc454b14314e47"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository$fetchUpdate$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;ILcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="970650ac037b1b3f"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository$fetchUpdate$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `postSlug` | `register:v5` | Unknown |
| `organizationActorUrn` | `register:v4` | Unknown |
| `trackingId` | `register:v3` | Unknown |
| `commentsCount` | `register:v0` | Unknown |
| `likesCount` | `register:v0` | Unknown |
| `moduleKey` | `register:v2` | Unknown |

Persisted queries: `voyagerFeedDashUpdates.bc35bc99d3bb62264f560bcda721b46a`.
Response fields: `feedDashUpdatesByPostSlug`.
Model declarations: `Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository$fetchUpdate$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="6cbc36ee73c97af4"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository$fetchUpdateForLegacyDeeplink$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SponsoredContentViewContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/UpdateDetailEntryPoint;ILcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="e47df604eb823f6c"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository$fetchUpdateForLegacyDeeplink$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository$fetchUpdateForLegacyDeeplink$1;`. See the model inventory for field types.

<a id="47fa87fc84198be5"></a>

## access$onSingleUpdateGraphQLResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;->access$onSingleUpdateGraphQLResponse(Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="065abbc6558d07e0"></a>

## fetchUpdate

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;->fetchUpdate(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/pegasus/gen/common/Urn;ILcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="bd25f68f0db98ee0"></a>

## fetchUpdateForLegacyDeeplink

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;->fetchUpdateForLegacyDeeplink(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Ljava/lang/String;ILcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SponsoredContentViewContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/UpdateDetailEntryPoint;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="c38321d8ea0dd9e9"></a>

## fetchUpdateWithSlug

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;->fetchUpdateWithSlug(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Ljava/lang/String;ILcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="1daab4ef5824c0e0"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/repo/updates/CounterMetricListener;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/contentcreation/shared/MediaAssetStatus;`. See the model inventory for field types.

<a id="518800961f99b77d"></a>

## onNetworkRetry

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/repo/updates/UpdatesNetworkRetryHandler;->onNetworkRetry(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="c86e15b207219284"></a>

## create$default

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.repo.updates.UpdatesRepositoryConfigFactory$create$6`.

```text
Lcom/linkedin/android/feed/framework/repo/updates/UpdatesRepositoryConfigFactory;->create$default(Lcom/linkedin/android/feed/framework/repo/updates/UpdatesRepositoryConfigFactory;Lcom/linkedin/android/infra/paging/PagedConfig;Ljava/lang/String;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function0;Lkotlin/jvm/functions/Function2;Lkotlin/jvm/functions/Function4;Lcom/linkedin/android/feed/framework/metrics/FeedMetricsConfig;I)Lcom/linkedin/android/feed/framework/repo/updates/UpdatesRepositoryConfigFactory$create$6;
```


<a id="805dd86a39a6de4e"></a>

## onTrackImpressionForCustomEndpoint

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/sponsoredtracking/SponsoredImpressionEventHandler;->onTrackImpressionForCustomEndpoint(Lcom/linkedin/android/litrackinglib/viewport/ImpressionData;Landroid/view/View;Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/sponsoredtracking/SponsoredImpressionEventHandler;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredMetadata;`. See the model inventory for field types.

<a id="90de5d4b7391eba0"></a>

## trackWithNullableView

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/tracking/FeedActionEventTracker;->trackWithNullableView(Landroid/view/View;Lcom/linkedin/android/feed/framework/tracking/FeedTrackingDataModel;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/gen/avro2pegasus/events/common/ActionCategory;Ljava/lang/String;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `backendUpdateUrn` | `toString(register:v16)` | Unknown |
| `actionType` | `register:v4` | Unknown |

Persisted queries: `inSessionRelevanceVoyagerFeedDashClientSignal.4798d0f0b4813e4787c167a76e2336ec`.
Response fields: `doUpdateActionFeedDashClientSignal`.
Model declarations: `Lcom/linkedin/android/feed/framework/tracking/FeedTrackingDataModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredMetadata;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="4213b3dd82b0aaef"></a>

## newInstance

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.plugin.linkedinvideo.FeedLinkedInVideoEntityTransformer`.

```text
Lcom/linkedin/android/feed/framework/tracking/FeedActionEventTracker_Factory;->newInstance(Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/datamanager/CacheRepository;Lcom/linkedin/android/feed/framework/tracking/FeedActionEventTracker;Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/FeedCommonLinkedInVideoClickListeners;Lcom/linkedin/android/feed/framework/action/clicklistener/detailpage/UpdateDetailPageClickListenerCreator;Lcom/linkedin/android/feed/framework/core/image/FeedImageViewModelUtils;Lcom/linkedin/android/feed/framework/core/text/FeedTextViewModelUtils;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/feed/framework/action/savestate/FeedSaveStateUtil;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/feed/framework/action/url/FeedUrlClickListenerFactory;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/feed/framework/action/updateattachment/SponsoredUpdateAttachmentUtils;Lcom/linkedin/android/feed/framework/presenter/component/entity/FeedEntityViewPortHandler$Factory;Lcom/linkedin/android/media/framework/MediaCachedLix;)Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/FeedLinkedInVideoEntityTransformer;
```


<a id="281d4814ef8e87f5"></a>

## newInstance

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.plugin.linkedinvideo.FeedCommonLinkedInVideoClickListeners`.

```text
Lcom/linkedin/android/feed/framework/tracking/FeedActionEventTracker_Factory;->newInstance(Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/datamanager/CacheRepository;Lcom/linkedin/android/feed/framework/tracking/FeedActionEventTracker;Lcom/linkedin/android/feed/framework/plugin/live/FeedCommonLiveVideoClickListeners;Lcom/linkedin/android/promo/LegoTracker;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/feed/framework/action/url/FeedUrlClickListenerFactory;Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/caption/FeedVideoCaptionClickListenerHelper;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/media/framework/MediaCachedLix;)Lcom/linkedin/android/feed/framework/plugin/linkedinvideo/FeedCommonLinkedInVideoClickListeners;
```


<a id="296e740a18d2c84b"></a>

## create

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.tracking.FeedImpressionEventHandler`.

```text
Lcom/linkedin/android/feed/framework/tracking/FeedImpressionEventHandler$Factory;->create(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentViewModel;)Lcom/linkedin/android/feed/framework/tracking/FeedImpressionEventHandler;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentViewModel;`. See the model inventory for field types.

<a id="4eb0b552dc4dfdbb"></a>

## onLeaveViewPort

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/tracking/insession/FeedUpdateImpressionSignalHandler;->onLeaveViewPort(ILandroid/view/View;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `backendUpdateUrn` | `toString(field:Lcom/linkedin/android/feed/framework/tracking/insession/FeedUpdateImpressionSignalHandler;->backendUpdateUrn Lcom/linkedin/android/pegasus/gen/common/Urn;)` | Unknown |
| `duration` | `valueOf(register:v7,register:v8)` | Unknown |
| `durationStartTime` | `valueOf(field:Lcom/linkedin/android/feed/framework/tracking/insession/FeedUpdateImpressionSignalHandler;->durationStartTime J,register:v4)` | Unknown |

Persisted queries: `inSessionRelevanceVoyagerFeedDashClientSignal.8c8e637b84ff29e4b7eaa9a49072616c`.
Response fields: `doUpdateImpressionFeedDashClientSignal`.
Model declarations: `Lcom/linkedin/android/feed/framework/tracking/insession/FeedUpdateImpressionSignalHandler;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="305b1244149f2829"></a>

## getNoOp

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataFlow$$ExternalSyntheticLambda1`.

```text
Lcom/linkedin/android/feed/framework/transformer/BuilderModifier;->getNoOp()Lcom/linkedin/android/datamanager/DataFlow$$ExternalSyntheticLambda1;
```


<a id="02894ab0570828ca"></a>

## toPresenter

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.presenter.component.carousel.FeedCarouselPresenter$Builder`.

```text
Lcom/linkedin/android/feed/framework/transformer/carousel/FeedCarouselContentTransformer;->toPresenter(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/carousel/CarouselContent;)Lcom/linkedin/android/feed/framework/presenter/component/carousel/FeedCarouselPresenter$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InsightViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/connect/ConnectAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/connect/ConnectActionStateType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/CompanyFollowingTrackingContextModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/FollowAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/carousel/CarouselContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/carousel/CarouselItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/button/ButtonComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/carousel/FeedCarouselComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/creative/CreativeComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/discoveryentity/FeedDiscoveryEntityComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/event/EventComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/job/JobComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.

<a id="afc02990b93f991a"></a>

## toPresenter

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.presenter.component.carouselupdate.FeedCarouselUpdatePresenter$Builder`.

```text
Lcom/linkedin/android/feed/framework/transformer/carouselupdate/FeedCarouselUpdateTransformer;->toPresenter(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;I)Lcom/linkedin/android/feed/framework/presenter/component/carouselupdate/FeedCarouselUpdatePresenter$Builder;
```

Model declarations: `Lcom/linkedin/android/feed/framework/action/updateaction/UpdateActionModel;`, `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/feed/framework/update/UpdateCollapseViewData$UpdateActionCollapseViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/carousel/CarouselContentType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/button/ButtonComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/commentary/CommentaryComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/conversations/ConversationsComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/document/DocumentComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/image/ImageComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LinkedInVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/VideoCarouselItemComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/togglebutton/ToggleButtonAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/togglebutton/ToggleButtonComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/ConfirmationComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/controlmenu/UpdateActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/DetailPageType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoTheme;`, `Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;`, `Lcom/linkedin/android/pegasus/merged/gen/documentcontent/DocumentResolutionPages;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="cc3fd763f2fa91c0"></a>

## toPresenters

DEX: `classes3.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/feed/framework/transformer/component/FeedComponentTransformer;->toPresenters(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;Lcom/google/firebase/messaging/GmsRpc;)Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InsightViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/FeedComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/button/ButtonComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/discoverygrid/FeedDiscoveryGridComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/document/DocumentComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/dynamicpolls/DynamicPollComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/dynamicpolls/DynamicPollCurrentQuestion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/insight/InsightComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/job/JobComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/linkedinvideo/LinkedInVideoComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/polls/PollSummary;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/scheduledlive/ScheduledLiveContentComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/DetailPageType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/navigation/FeedNavigationContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredActivityType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/sponsoredcontent/metadata/SponsoredMetadata;`, `Lcom/linkedin/android/pegasus/merged/gen/documentcontent/Document;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/MediaSource;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`, `Lpegasus/com/linkedin/android/pegasus/merged/gen/mediaInfra/C2paManifestData;`. See the model inventory for field types.

<a id="764b4aec756607c1"></a>

## toPresenters

DEX: `classes3.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/feed/framework/transformer/component/announcement/FeedAnnouncementComponentTransformer;->toPresenters(Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/announcement/AnnouncementComponent;)Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/announcement/AnnouncementComponent;`. See the model inventory for field types.

<a id="ce359cd553d0ec68"></a>

## toPresenter$default

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.presenter.component.button.FeedButtonPresenter$Builder`.

```text
Lcom/linkedin/android/feed/framework/transformer/component/button/FeedButtonComponentTransformer;->toPresenter$default(Lcom/linkedin/android/feed/framework/transformer/component/button/FeedButtonComponentTransformer;Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/button/ButtonComponent;)Lcom/linkedin/android/feed/framework/presenter/component/button/FeedButtonPresenter$Builder;
```


<a id="3a830da8b498cb1c"></a>

## toPresenters

DEX: `classes3.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/feed/framework/transformer/component/commentary/FeedCommentaryComponentTransformer;->toPresenters(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/commentary/CommentaryComponent;Lcom/linkedin/android/feed/framework/transformer/BuilderModifier;Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;)Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TranslatedTextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/commentary/CommentaryComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`. See the model inventory for field types.

<a id="f7b0b11b75d831e8"></a>

## toPresenter

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.presenter.component.interstitial.FeedInterstitialPresenter$Builder`.

```text
Lcom/linkedin/android/feed/framework/transformer/component/interstitial/FeedInterstitialTransformer;->toPresenter(Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialComponent;)Lcom/linkedin/android/feed/framework/presenter/component/interstitial/FeedInterstitialPresenter$Builder;
```

Model declarations: `Lcom/linkedin/android/feed/framework/presentercreator/update/UpdateContext;`, `Lcom/linkedin/android/feed/framework/tracking/FeedTrackingDataModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialNavigationClickThroughAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialTemplateType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`. See the model inventory for field types.

<a id="a401215dd8841e4f"></a>

## toPresenter

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.presenter.miniupdate.MiniUpdatePresenter$Builder`.

```text
Lcom/linkedin/android/feed/framework/transformer/miniupdate/FeedMiniUpdateTransformer;->toPresenter(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdate;Lcom/linkedin/android/feed/framework/transformer/miniupdate/MiniUpdateTransformationConfig;)Lcom/linkedin/android/feed/framework/presenter/miniupdate/MiniUpdatePresenter$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdateActorComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdateContextualDescriptionComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/miniupdate/MiniUpdateMetadata;`. See the model inventory for field types.

<a id="741e72145a3e413b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/transformer/miniupdate/MiniUpdateTransformationConfig$Builder;-><init>()V
```


<a id="1cc2e63eb188efe6"></a>

## build

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.transformer.miniupdate.MiniUpdateTransformationConfig`.

```text
Lcom/linkedin/android/feed/framework/transformer/miniupdate/MiniUpdateTransformationConfig$Builder;->build()Lcom/linkedin/android/feed/framework/transformer/miniupdate/MiniUpdateTransformationConfig;
```


<a id="d0d4ec7e0b7da396"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/transformer/nextbestaction/FeedNextBestActionRemoveConnectionTransformer$handleRemoveConnectionAction$removeConnectionDialogClickListener$1;->onClick(Landroid/content/DialogInterface;I)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/transformer/nextbestaction/FeedNextBestActionRemoveConnectionTransformer$handleRemoveConnectionAction$removeConnectionDialogClickListener$1;`. See the model inventory for field types.

<a id="b419eeb3cb592dd8"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/transformer/nextbestaction/FeedNextBestActionSurveyOptionTransformer$createSingleSelectChipOnClickListener$1;->onClick(Landroid/view/View;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `associatedSettingType` | `register:v12` | Unknown |

Persisted queries: `voyagerFeedDashUpdateFeedback.0ba2e6ad3c3dcf230571fc1f243671f2`.
Response fields: `doTurnOffFeedSettingFeedDashUpdateFeedback`.
Model declarations: `Lcom/linkedin/android/feed/framework/transformer/nextbestaction/FeedNextBestActionSurveyOptionTransformer$createSingleSelectChipOnClickListener$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/CompanyFollowingTrackingContextModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/actions/follow/FollowAction;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="acc150f2abf224db"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/transformer/overlay/FeedCoachEntryTooltipTransformer;-><clinit>()V
```


<a id="8e90a1561a7925a5"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/transformer/overlay/FeedUpdateMediaDoubleTapToLikeOverlayTransformer;-><clinit>()V
```


<a id="0cbd1e58beaf3baa"></a>

## toPresenter

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.presenter.component.socialactions.FeedSocialActionsPresenter$Builder`.

```text
Lcom/linkedin/android/feed/framework/transformer/socialactions/FeedSocialActionsTransformer;->toPresenter(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;)Lcom/linkedin/android/feed/framework/presenter/component/socialactions/FeedSocialActionsPresenter$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TriggerAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/ShareAudience;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentsMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/MessagePermission;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialPermissions;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="65fb0750901ac4c3"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig$Builder;-><init>()V
```


<a id="950418befa344ba4"></a>

## build

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig`.

```text
Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig$Builder;->build()Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;
```


<a id="8509822259cb4551"></a>

## logRequest

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/util/FeedDebugUtils;->logRequest(Ljava/util/List;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/infra/graphql/GraphQLUtil;)V
```

Path/URL literals (presence does not prove endpoint use): `https://linkedin.com`.

<a id="8f87b49c08a1450e"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/view/core/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="8a5527017442292a"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/feed/framework/view/core/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="5ea91b521b430186"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/feed/framework/view/core/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="4b67cd4884c74597"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/framework/view/plugin/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="86b7436910b5f95f"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/feed/framework/view/plugin/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="39aed32245b60bd8"></a>

## fetchFeedOccasionWithOccasionType

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/feed/pages/celebrations/OccasionRepository;->fetchFeedOccasionWithOccasionType(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/OccasionType;Ljava/lang/Boolean;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/LiveData;
```


<a id="7625d8774541ca92"></a>

## writeOccasionToCache

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/feed/pages/celebrations/OccasionRepository;->writeOccasionToCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/Occasion;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="406d73bf81b63ee8"></a>

## onLoadWithArgument

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/feed/pages/celebrations/creation/CelebrationCreationFeature$3;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/feed/pages/celebrations/creation/CelebrationCreationFeature$SingleOccasionParams;`. See the model inventory for field types.

<a id="68e70f4fb1f6137b"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/celebrations/creation/CelebrationTemplateChooserFragment$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ImageUrl$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttribute$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttributeData$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/CelebrationTemplate;`. See the model inventory for field types.

<a id="66c4378f773e7bb3"></a>

## postCelebration

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/celebrations/sharing/CelebrationDetourManager;->postCelebration(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/CelebrationForCreate$Builder;Landroidx/lifecycle/MutableLiveData;)V
```


<a id="64936a932a740e91"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/feed/pages/controlmenu/UpdateControlMenuActionFeature$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="6bb0ea7bfa134126"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/devtool/AdOptionsAdapter$AdOptionViewHolder$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```


<a id="f026e80492a53901"></a>

## provideFeedDevSettings

DEX: `classes3.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/feed/pages/devtool/FeedDevSettingsFragmentModule;->provideFeedDevSettings(Lcom/linkedin/android/infra/navigation/NavigationController;Lcom/linkedin/consistency/ConsistencyManager;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/lixclient/LixManager;Lcom/linkedin/android/lixclient/GuestLixManager;Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/infra/navigation/FragmentCreator;Lcom/linkedin/android/feed/framework/RefreshFeedManager;Ljava/util/Map;)Ljava/util/List;
```


<a id="e0e9f93793884c77"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/devtool/ForceAdsToFeedFragment$$ExternalSyntheticLambda1;->onClick(Landroid/view/View;)V
```


<a id="26bf1b674fc02096"></a>

## forceAd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/devtool/ForceAdsToFeedFragment;->forceAd(Ljava/lang/String;Ljava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `/`, `https://www.linkedin.com`.

<a id="dd2db7edf91de9a0"></a>

## onViewCreated

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/devtool/ForceAdsToFeedFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="f3685a0bbb4d238b"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/graphql/FeedPagesGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerFeedDashCelebration.88d2a02cf5650c2f889c7f1bb0ff5adb`, `voyagerFeedDashMainFeed.8a3a2fc70646e2b7462e79e23cee3935`, `voyagerFeedDashOccasions.32a5bb34a46dcdc33497167f9a0430e6`, `voyagerFeedDashOccasions.5065ed901554a497dbf5e30a9a0b67e3`, `voyagerFeedDashReshareFeed.c6dc244474158ca593b5307ac004260c`, `voyagerFeedDashUpdatesDebug.24281045f7c0441ca7c8a62cc4e4dd73`, `voyagerFeedDashUpdatesDebug.df0956a05c5319f71df896da143217b2`.

<a id="b035b107edb5d8e5"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/graphql/FeedPagesGraphQLClient;-><init>()V
```


<a id="054d8b3319225e09"></a>

## feedDashOccasionsByFindOccasion

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/feed/pages/graphql/FeedPagesGraphQLClient;->feedDashOccasionsByFindOccasion(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/OccasionType;Ljava/lang/Boolean;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `occasionType` | `parameter:arg0` | Unknown |
| `isCompanyActor` | `parameter:arg1` | Unknown |
| `profileProjectUrn` | `register:v5` | Unknown |

Persisted queries: `voyagerFeedDashOccasions.5065ed901554a497dbf5e30a9a0b67e3`.
Response fields: `feedDashOccasionsByFindOccasion`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/Occasion;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="8db6b8aa055aa29b"></a>

## getDataManagerRequest

DEX: `classes2.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/feed/pages/main/MainFeedFragment$$ExternalSyntheticLambda3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `JOBS_DASH_POST_APPLY_PSQ_SUBMISSION`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/assessments/ScreeningSurveyForm$Builder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="a5d404a358f202ff"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/main/MainFeedFragment$3;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/groups/dash/entity/pendingpost/GroupsPendingPostsFragment;`, `Lcom/linkedin/android/groups/dash/managemembers/GroupsDashManageFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/help/linkedin/answer/101118`, `/psettings/select-language-for-translation`, `http://linkedin.com/learning/recommendations`, `https://www.linkedin.com/help/linkedin/answer/122358`, `https://www.linkedin.com/help/linkedin/answer/a548363`.

<a id="00f79071f86c9f1e"></a>

## onStartedDisplayingNewFeed

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/main/MainFeedFragment;->onStartedDisplayingNewFeed(Lcom/linkedin/android/architecture/data/StoreType;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumFunnelCommonHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellRedirectPageType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`. See the model inventory for field types.

<a id="3eb70acd37850773"></a>

## showErrorView$2

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/main/MainFeedFragment;->showErrorView$2(Ljava/lang/Throwable;)V
```


<a id="a531b2b3f588e214"></a>

## newTransformationConfig

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.transformer.update.UpdateTransformationConfig`.

```text
Lcom/linkedin/android/feed/pages/main/MainFeedUpdateTransformationConfigFactory;->newTransformationConfig(Lcom/linkedin/android/feed/framework/core/FeedRenderContext;Lcom/linkedin/android/feed/framework/update/UpdateViewDataProvider;Lcom/linkedin/android/architecture/feature/FeatureViewModel;)Lcom/linkedin/android/feed/framework/transformer/update/UpdateTransformationConfig;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="991d05c277901d39"></a>

## createGraphQLRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/feed/pages/main/MainFeedUpdatesConfigFactory;->createGraphQLRequest(IILjava/lang/String;Lcom/linkedin/android/feed/pages/main/highlightedupdate/MainFeedHighlightedUpdateManager;Lkotlin/jvm/functions/Function1;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `paginationToken` | `register:v10` | Unknown |
| `start` | `register:v8` | Unknown |
| `count` | `register:v9` | Unknown |
| `sortOrder` | `register:v1` | Unknown |
| `battery` | `register:v3` | Unknown |
| `connectionType` | `register:v0` | Unknown |
| `highlightedUpdateUrn` | `register:v4` | Unknown |
| `highlightedUpdateType` | `register:v5` | Unknown |
| `highlightedUpdateTrackingId` | `register:v2` | Unknown |

Persisted queries: `voyagerFeedDashMainFeed.8a3a2fc70646e2b7462e79e23cee3935`.
Response fields: `feedDashMainFeedByMainFeed`.
Model declarations: `Lcom/linkedin/android/feed/pages/main/sort/MainFeedSortOrderUtil;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FeedMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/device/ConnectionType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="d77e51a7f518ba0d"></a>

## createUpdatesRepositoryConfig$default

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.framework.repo.updates.UpdatesRepositoryConfigFactory$create$6`.

```text
Lcom/linkedin/android/feed/pages/main/MainFeedUpdatesConfigFactory;->createUpdatesRepositoryConfig$default(Lcom/linkedin/android/feed/pages/main/MainFeedUpdatesConfigFactory;Lcom/linkedin/android/feed/pages/main/highlightedupdate/MainFeedHighlightedUpdateManager;Lcom/linkedin/android/feed/pages/main/MainFeedUpdatesFeature$$ExternalSyntheticLambda2;I)Lcom/linkedin/android/feed/framework/repo/updates/UpdatesRepositoryConfigFactory$create$6;
```


<a id="eebef2b88aba5f71"></a>

## onLoadingFinished

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/main/OfflineMainFeedManager$onFirstPageSuccess$2$1;->onLoadingFinished(Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata$Builder;`. See the model inventory for field types.

<a id="bbe04f1dd85f77b8"></a>

## legoCoolOff

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/main/qualtricssurvey/FeedQualtricsSurveyManager;->legoCoolOff(Lcom/linkedin/android/infra/compose/PresenterContentKt$$ExternalSyntheticLambda5;)V
```


<a id="4456747f1b793c4a"></a>

## fetchRateTheAppContextLiveData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/main/ratetheapp/MainFeedRateTheAppFeature;->fetchRateTheAppContextLiveData()V
```

Persisted queries: `voyagerNotificationsDashRateTheAppContext.26590a5dc8a3e87f595e33b980799233`.
Response fields: `notificationsDashRateTheAppContext`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/RateTheAppContext;`. See the model inventory for field types.

<a id="b200e9da8f4fcc87"></a>

## provideUpdate

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/main/socialshare/MainFeedScreenCaptureUpdateProvider;->provideUpdate(Landroidx/lifecycle/MutableLiveData;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/presenter/update/UpdatePresenter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="175d13dc172d8bb7"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/feed/pages/mock/MockFeedFeature$$ExternalSyntheticLambda3;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FeedMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/Group;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupAdminSettings;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApproval;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalCriteria;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/groups/GroupJoinRequestAutoApprovalSettings;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="7c4da0f44349339f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/mock/MockFeedFeature;-><init>(Lcom/linkedin/android/feed/pages/graphql/FeedPagesGraphQLClient;Lcom/linkedin/android/infra/feature/NavigationResponseStore;Lcom/linkedin/android/feed/framework/repo/updates/UpdatesRepositoryConfigFactory;Lcom/linkedin/android/feed/framework/BaseUpdatesFeatureDependencies;Lcom/linkedin/android/feed/framework/repo/updates/UpdatesRepository$Factory;Lcom/linkedin/android/feed/framework/update/UpdateItemTransformer$Factory;)V
```


<a id="3cd5c257c5561396"></a>

## createGraphQLRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/feed/pages/mock/MockFeedFeature;->createGraphQLRequest(II)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `urns` | `singletonList(toString(register:v0))` | Unknown |
| `start` | `register:v7` | Unknown |
| `count` | `register:v8` | Unknown |
| `feedType` | `register:v0` | Unknown |
| `updateContentFilters` | `register:v3` | Unknown |
| `enablePalette` | `register:v6` | Unknown |

Persisted queries: `voyagerFeedDashUpdatesDebug.24281045f7c0441ca7c8a62cc4e4dd73`, `voyagerFeedDashUpdatesDebug.df0956a05c5319f71df896da143217b2`.
Response fields: `feedDashUpdatesDebugByDebugUrnList`, `feedDashUpdatesDebugByMockFeed`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FeedMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/debug/DebugUpdate;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/debug/MockFeedType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/debug/MockFeedUpdateContentFilter;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="ec4fd397811ee92b"></a>

## invoke

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/feed/pages/mock/miniupdate/MockMiniUpdatesFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/batch/BatchGet;`. See the model inventory for field types.

<a id="d5b66cf7137d57c8"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/repost/RepostRepository$publishRepost$1;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/repost/Repost;Landroidx/collection/ArrayMap;Lcom/linkedin/android/feed/pages/repost/RepostRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="79c592624b529652"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/feed/pages/repost/RepostRepository$publishRepost$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `FEED_REPOSTS`.
Model declarations: `Lcom/linkedin/android/feed/pages/repost/RepostRepository$publishRepost$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/repost/Repost;`. See the model inventory for field types.

<a id="6f92a025ce9bb080"></a>

## onChanged

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/repost/SelectRepostBottomSheetFragment$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/feed/pages/repost/SelectRepostBottomSheetFragment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextAttributeData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/FeedbackData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PromptComponentV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PromptDataV2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/PromptHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/TriggerAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/actor/ActorComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/repost/Repost;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/SocialDetail;`. See the model inventory for field types.

<a id="b7c8847c4fb8b638"></a>

## increaseRepostCountAndUpdateConsistency

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/repost/ShareAsIsFeature;->increaseRepostCountAndUpdateConsistency(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SocialActivityCounts;`. See the model inventory for field types.

<a id="f552ee158a7ec062"></a>

## publishRepost

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/feed/pages/repost/ShareAsIsFeature;->publishRepost(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/repost/Repost$Builder;`. See the model inventory for field types.

<a id="675a81296fe9cadd"></a>

## createGraphQLRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/feed/pages/sharelist/ShareListFeature;->createGraphQLRequest(IILjava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `targetUrn` | `valueOf(field:Lcom/linkedin/android/feed/pages/sharelist/ShareListFeature;->shareUrn Lcom/linkedin/android/pegasus/gen/common/Urn;)` | Unknown |
| `paginationToken` | `register:v6` | Unknown |
| `start` | `register:v4` | Unknown |
| `count` | `register:v5` | Unknown |

Persisted queries: `voyagerFeedDashReshareFeed.c6dc244474158ca593b5307ac004260c`.
Response fields: `feedDashReshareFeedByReshareFeed`.
Model declarations: `Lcom/linkedin/android/feed/pages/sharelist/ShareListFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="102937a67bdccda7"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/pages/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="55618376eb0dc2ee"></a>

## getDataBinder

DEX: `classes3.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/feed/pages/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="cc4026a7c97932ec"></a>

## onCreateView

DEX: `classes3.dex`. Return: `android.view.View`.

```text
Lcom/linkedin/android/feed/pages/yearinreview/YearInReviewFragment;->onCreateView(Landroid/view/LayoutInflater;Landroid/view/ViewGroup;Landroid/os/Bundle;)Landroid/view/View;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a9499002`.

<a id="07cd380b42b809c2"></a>

## RequestFocusOnWindowFocus

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/sdui/components/reactionbutton/ReactionButtonKt;->RequestFocusOnWindowFocus(Landroidx/compose/ui/focus/FocusRequester;Landroidx/compose/runtime/Composer;I)V
```


<a id="aac2bd0f955c7641"></a>

## HandleFullyVisibleHoldToConfirm

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/sdui/components/reactionbutton/ReactionMenuItemChargeKt;->HandleFullyVisibleHoldToConfirm(Lcom/linkedin/android/feed/sdui/components/reactionbutton/ReactionMenuItemState;Lcom/linkedin/android/feed/sdui/components/reactionbutton/ReactionItemSelectionState;ZLcom/linkedin/android/feed/sdui/components/reactionbutton/ChargeAnimationConfig;Lkotlin/jvm/functions/Function0;Landroidx/compose/runtime/Composer;I)V
```


<a id="8f317f467ae5492d"></a>

## ReactionMenuItem

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/sdui/components/reactionbutton/ReactionMenuItemKt;->ReactionMenuItem(Lcom/linkedin/android/feed/sdui/components/reactionbutton/ReactionMenuItemState;Lcom/linkedin/sdui/viewdata/image/ImageAssetViewData;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/tracking/UiTrackingInfo;Landroidx/compose/ui/Modifier;Lcom/linkedin/sdui/viewdata/feed/reactionbutton/ChargeTriggerPropertiesViewData;Lkotlin/jvm/functions/Function0;Lcom/linkedin/sdui/viewdata/feed/reactionbutton/ReactionMenuItemAnimationOverlayViewData;Lkotlin/jvm/functions/Function1;Landroidx/compose/runtime/Composer;I)V
```


<a id="6c4cf6d6953c7d32"></a>

## onGIE

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/feed/tracking/SponsoredUpdateTrackingCallback;->onGIE(Lcom/linkedin/android/litrackingcompose/ui/ViewNameHierarchyNode;Lcom/linkedin/android/litrackinglib/viewport/ImpressionData;)V
```


<a id="c48eae20fa155a81"></a>

## provideFeedFrameworkGraphQLClient

DEX: `classes3.dex`. Return: `com.linkedin.android.feed.pages.graphql.FeedPagesGraphQLClient`.

```text
Lcom/linkedin/android/feed/util/FeedApplicationModule$Companion;->provideFeedFrameworkGraphQLClient(Lcom/linkedin/android/infra/graphql/GraphQLUtil;)Lcom/linkedin/android/feed/pages/graphql/FeedPagesGraphQLClient;
```
