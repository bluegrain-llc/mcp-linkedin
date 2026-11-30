# messaging: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [createUri](#6716351aa4249dc5) | arg0: com.linkedin.android.infra.shared.Routes, arg1: java.lang.String, arg2: com.linkedin.android.messaging.MessagingRoutes$MessagingQueryBuilder, arg3: java.lang.String |  |
| [getConversationAccessCodesRoute](#74d7936d7f08dce5) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: boolean | MESSAGING_CONVERSATIONS |
| [attachViewData](#cf084be752988bd9) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [handleAwayStatusChangeNetworkResponse](#6c9da1cdfba1e065) | arg0: com.linkedin.android.architecture.data.Resource, arg1: int |  |
| [onClick](#001354021a33d142) | arg0: android.view.View |  |
| [<init>](#dbf5db4aaaf320ce) | arg0: com.linkedin.android.messaging.away.MessagingAwayStatusPresenter, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder[] |  |
| [onClick](#632775b93b29c816) | arg0: android.view.View |  |
| [saveChanges](#51def717b5868d58) | arg0: com.linkedin.android.messaging.away.MessagingAwayStatusViewData | voyagerMessagingDashAwayStatusV2.1f4481f6520fcf9ac74cd8451b486b7c |
| [invokeSuspend](#09872c26cf272b6d) | arg0: java.lang.Object |  |
| [getAwayStatus](#a5b623c652ea6254) | arg0: com.linkedin.android.tracking.v2.event.PageInstance | voyagerMessagingDashAwayStatusV2.b08e166509d0a8212cefecc3e737377b |
| [invoke](#83ab42de1258ca0e) | arg0: java.lang.Object | MESSAGING_DASH_NUDGE |
| [markCirclesInvitationAsRead](#34c1d6263df3b46f) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.CircleInvitation |  |
| [updateCirclesInvitationViewData](#770e6f475138d2d5) |  |  |
| [invoke](#d079d7ae6bd37f78) |  |  |
| [onChanged](#f45adcf9c2bc8e0c) | arg0: java.lang.Object |  |
| [invoke](#45e331ae33b98d83) | arg0: java.lang.Object |  |
| [onLoadWithArgument](#a3bf2cef1218747a) | arg0: java.lang.Object |  |
| [access$100](#b5884886bce40748) | arg0: com.linkedin.android.messaging.compose.ComposeFeature, arg1: com.linkedin.android.messaging.compose.ComposeFeature$FetchSuggestedRecipientArguments |  |
| [getProfile](#950e83154b5ab2c0) | arg0: java.lang.String |  |
| [onViewCreated](#fd47f29876e71a4c) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [invokeSuspend](#b524ef3e2c51e855) | arg0: java.lang.Object |  |
| [invoke](#0acf39e6b857fabf) |  | voyagerMessagingDashConversationNudges.b3752e082f368bf822393a6312a3153c |
| [invokeSuspend](#c69ea1ce3787e022) | arg0: java.lang.Object |  |
| [invokeSuspend](#8f375097f568f313) | arg0: java.lang.Object |  |
| [invokeSuspend](#b5935765f7b0d57e) | arg0: java.lang.Object |  |
| [invokeSuspend](#cbf8131302f06c71) | arg0: java.lang.Object |  |
| [onClick](#9141213fa904f0d0) | arg0: android.view.View |  |
| [onClick](#1d7c2594dbc27d9b) | arg0: android.view.View |  |
| [onViewCreated](#094f48de3e5a1b05) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [attachViewData](#e591a9b9ee0cecab) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [onClick](#383681d2a2bf5770) | arg0: android.view.View | MESSAGING_DASH_SECONDARY_INBOX |
| [attachViewData](#17d22621bdd2992f) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [invokeSuspend](#5a46e17598a836f6) | arg0: java.lang.Object |  |
| [invokeSuspend](#79312d87e7cf4a1f) | arg0: java.lang.Object |  |
| [invokeSuspend](#0083404d2a58c1a7) | arg0: java.lang.Object |  |
| [invokeSuspend](#8d806f74380d3f10) | arg0: java.lang.Object |  |
| [collect](#91a8d0dfc728aa8b) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [invokeSuspend](#0b2b26a100a8ef39) | arg0: java.lang.Object |  |
| [invokeSuspend](#84607e58bc38ee13) | arg0: java.lang.Object |  |
| [invokeSuspend](#9ae697eaa9c84a38) | arg0: java.lang.Object |  |
| [invokeSuspend](#143f75c888d4d801) | arg0: java.lang.Object |  |
| [collect](#383477ecbefd06f3) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [getConferenceClientLiveData](#b937c8b31c2eb68e) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: boolean, arg2: boolean |  |
| [fetchVideoConferenceAccessToken](#f48278485642fdec) |  |  |
| [onChanged](#692062b44237de59) | arg0: java.lang.Object |  |
| [onClick](#e226f1a5b6f8e5b4) | arg0: android.view.View | voyagerNotificationsDashDirectConnectFeedback.b0702fa233b8f050cef900b41ed47d1e |
| [invoke](#0839ed0e7f62ed96) | arg0: java.lang.Object |  |
| [prewarmAccessToken](#0399e5f4fd254168) | arg0: long, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String |  |
| [sendRingingAckWithRetry](#bddd5e1e3e2e7a45) | arg0: int, arg1: java.lang.String |  |
| [fetchFeedUpdate](#0e53ffbeb7a60ee5) | arg0: com.linkedin.android.messaging.messagelist.MessagingFeedUpdateFeature, arg1: com.linkedin.android.messaging.feed.MessagingFeedUpdateViewData, arg2: androidx.lifecycle.MediatorLiveData, arg3: com.linkedin.android.architecture.feature.FeatureViewModel |  |
| [canAccessInMailAndGenerativeAI](#df4b2c96ea1adda1) |  |  |
| [fetchPremiumGeneratedMessageQueryContextBasedMessage](#d98c839c5ab26a62) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.PremiumGeneratedMessageQueryContextForInput, arg1: int | voyagerMessagingDashPremiumGeneratedMessages.700f6b9808e088cf53dc013c31dde09c |
| [fetchUpdatedMessageForRefinementOption](#4f56a986a837dcbb) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.PremiumGeneratedMessageRefinementType, arg4: java.lang.String, arg5: int | voyagerPremiumDashGAIMessages.c4ef1379513f6d083861b107b0807367 |
| [getMessagingIntentsLiveData](#e8dc74ce9589753b) | arg0: java.lang.String, arg1: java.lang.String | voyagerMessagingDashPremiumGeneratedMessageIntents.61dab94fd04a9072031bc9dff839d451 |
| [getRewriteWithAIOptionsModule](#d365a901b9806a3b) | arg0: java.lang.String | voyagerPremiumDashRefinementOptionsModule.442291ba93c0386d4e6a16323b4b6ab2 |
| [onLoadWithArgument](#2328c6a66d064762) | arg0: java.lang.Object |  |
| [<init>](#2df7518981675d34) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.messaging.groupchatdetail.GroupConversationDetailHeaderTransformer, arg3: com.linkedin.android.messaging.groupchatdetail.GroupConversationDetailParticipantsTransformer, arg4: com.linkedin.android.messaging.groupchatdetail.GroupConversationDetailAddPeopleHeaderTransformer, arg5: com.linkedin.android.messaging.groupchatdetail.GroupConversationDetailsLearnMoreTransformer, arg6: com.linkedin.android.infra.transformer.ErrorPageTransformer, arg7: com.linkedin.android.messaging.repo.MessagingSdkRepository, arg8: com.linkedin.android.messaging.repo.MessagingPeopleRepository, arg9: com.linkedin.android.messaging.groupchatdetail.GroupChatsAddPeopleTypeaheadBundleFactory, arg10: com.linkedin.android.messaging.repo.LinkToChatRepository, arg11: com.linkedin.android.infra.savedstate.SavedState, arg12: android.os.Bundle |  |
| [onClick](#e9f96f27039104db) | arg0: android.view.View |  |
| [invoke](#d3085e67ecf7beeb) | arg0: java.lang.Object |  |
| [invoke](#2f472302846f8eed) |  |  |
| [invokeSuspend](#f97e42c14da861e0) | arg0: java.lang.Object |  |
| [invokeSuspend](#5e890f00f96975de) | arg0: java.lang.Object |  |
| [getInteractiveMessagingComponentsFlow](#c18c0d633aec1088) | arg0: kotlinx.coroutines.CoroutineScope | voyagerMessagingDashInteractiveMessagingComponents.69b036936eb223dacaba14cb29aa57e1 |
| [onClick](#5ba6b858b47c48db) | arg0: android.view.View |  |
| [<clinit>](#a4c23ff0b84c69ce) |  |  |
| [invokeSuspend](#194e9332542fa50f) | arg0: java.lang.Object |  |
| [collect](#d902f26334f0520a) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [<clinit>](#ec12a874fd84595e) |  |  |
| [invoke](#85aa554b5180587c) |  |  |
| [onChanged](#e673abcd15f9fa86) | arg0: java.lang.Object |  |
| [invokeSuspend](#8a2a5444ddaa20a4) | arg0: java.lang.Object |  |
| [invokeSuspend](#b7653ee0ae64904b) | arg0: java.lang.Object |  |
| [onEvent](#db3a2be3830440b0) | arg0: java.lang.Object | voyagerPremiumDashPremiumReferralsFlow.a8c7edd25547d84bb59fb04baabca7b6 |
| [onChanged](#344f1480913516fa) | arg0: java.lang.Object | voyagerIdentityDashProfiles.a9514b13fbbe46d365e1b7f8871360dc |
| [onEvent](#4c6675a6d4ce7fb3) | arg0: java.lang.Object |  |
| [access$2000](#8afabc1a7e61be75) | arg0: com.linkedin.android.messaging.messagelist.MessageListFragment, arg1: com.linkedin.android.pegasus.gen.voyager.common.lego.ActionCategory, arg2: boolean | PROFILE |
| [onViewCreated](#9ee6224887ec25a4) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [sendSdkMessageUpdates](#f96dc566100d308b) | arg0: com.linkedin.android.messaging.messagesend.KeyboardMessageSendData, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.RecruiterInMailCandidateReplyMessageCreate | MESSAGING_DASH_THIRD_PARTY_MEDIA |
| [fetch](#601f3acb785b9e94) | arg0: java.lang.Object |  |
| [fetch](#fa1adf495a99c98b) | arg0: java.lang.Object |  |
| [onClick](#d5c53d9c82f42bc0) | arg0: android.view.View | MESSAGING_DASH_SALE_MESSAGING |
| [invoke](#a2a2e465bc776da8) |  |  |
| [<init>](#0beccf281f6c546a) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.infra.CachedModelStore, arg4: com.linkedin.android.messenger.data.repository.ConversationReadRepository, arg5: com.linkedin.android.messenger.data.repository.MessageWriteRepository, arg6: com.linkedin.android.messaging.multisend.MessagingMultisendSendBannerTransformer, arg7: com.linkedin.android.infra.network.I18NManager, arg8: com.linkedin.android.messaging.repo.sdk.VoyagerMailboxConfigProvider, arg9: com.linkedin.android.infra.shared.MemberUtil, arg10: com.linkedin.android.feed.framework.repo.update.UpdateRepository, arg11: com.linkedin.android.profile.components.ProfileRepository, arg12: com.linkedin.android.rumclient.RumSessionProvider, arg13: kotlin.coroutines.CoroutineContext |  |
| [onBind](#b373c41fa92b54db) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [fetchRecipientSuggestionAndSaveToCacheIfNecessary](#01c097f5e69c041f) |  |  |
| [onSuggestedRecipientResponse](#21d54b9208ba6388) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [onCreate](#369fa0624d91495a) | arg0: android.os.Bundle |  |
| [makeDashBootstrapRequest](#e6af50f85812c031) | arg0: java.util.ArrayList, arg1: com.linkedin.android.coach.CoachChatRepository$1$$ExternalSyntheticLambda0, arg2: androidx.collection.ArrayMap | voyagerMessagingDashPresenceStatuses.34c0f44afe125266917222d1b89873b1 |
| [mapToBatchGet](#a6c27b71a119a3fb) | arg0: com.linkedin.android.graphqldatamanager.GraphQLResponse, arg1: java.util.ArrayList |  |
| [observeAsLiveData](#a38d5f87b89e4045) | arg0: java.util.ArrayList |  |
| [fetchDashComposeOption](#4ce460bad7a34da6) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.lang.String |  |
| [<init>](#11db57dd6bf14439) | arg0: com.linkedin.android.messaging.repo.ComposeRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#0ea48a7c0f7f55a2) |  | voyagerMessagingDashRecipientSuggestions.222b93ef5e11339b69e252b56d4e1b09, voyagerMessagingDashRecipientSuggestions.dc70b3c4806e2952e99709337c6dbd53 |
| [<init>](#7753c78e4c31c03a) | arg0: com.linkedin.android.messaging.repo.ComposeRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.util.List, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#e88c3e2588a50b55) | arg0: com.linkedin.android.messaging.repo.ComposeRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#f7cfe6cd011a85c1) |  |  |
| [fetchDashSelectedRecipients](#8aff25095e8b781a) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.util.List, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchDashSelectedRecipientsWithoutVerification](#f9b3417cc85c46f7) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.util.List, arg2: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [fetchSuggestionByPrioritizedConnection](#b06900c2aabf2d6e) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchComposeViewContext](#f483d539188ba935) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.util.List, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.compose.ComposeOptionType, arg3: java.lang.String, arg4: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg5: java.lang.String | voyagerMessagingDashComposeViewContexts.538d5e1bb70b9d4911a21ff601613e9c |
| [<init>](#3333c64c74aa5e62) | arg0: com.linkedin.android.careers.launchpad.UpdateProfileRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#24e707f72b21b5eb) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#b59e57218fe8a1fd) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [<init>](#b93e6ac02f73ac59) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#a65078a137bee8c2) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String |  |
| [getDataManagerRequest](#57aacc773ca9ca5b) |  | CONTENT_CREATION_DASH_EXTERNAL_URL_PREVIEW, IDENTITY_NORMALIZED_PROFILES, PROFILE, PROFILE_DASH, RELATIONSHIPS_DASH_COHORTS |
| [fetchLeadGenForm](#ba6d244e85b18027) | arg0: com.linkedin.android.pegasus.gen.common.Urn |  |
| [<init>](#96d60ef9eef30117) | arg0: com.linkedin.android.datamanager.DataManager, arg1: android.net.Uri, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: int |  |
| [<init>](#a7ac2e23f1ba3e06) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: android.net.Uri, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#b524e4e7a7a4e8d7) |  |  |
| [sendMessage](#8fdc6486bf07e563) | arg0: com.linkedin.android.messaging.event.MessageSenderInput |  |
| [fetchFeatureAccess](#a9d4621173aa18ef) | arg0: java.util.List |  |
| [<init>](#effda5e6fbf641ae) |  |  |
| [emit](#819ac8ef4852d92d) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [collect](#5b58dcfb61163713) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [<init>](#f87fd549b7ed8262) | arg0: com.linkedin.android.messaging.repo.RecipientSuggestionRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#4eb480c3858e614a) |  |  |
| [fetchDashSuggestedRecipientList](#f3d3968b4dcf73d9) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchDashSuggestedRecipientsWithoutVerification](#5c2b38f0305301ee) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchTypeahead](#dec3cf0d13710017) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: java.util.List, arg3: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [invoke](#66dcd33a4e852baf) |  | voyagerMessagingDashCircleInvitations.46ad5ebffb0893775eb31e237db4e608, voyagerMessagingDashCircleInvitations.8d62073f6cfba11a4579f1f514e2b3cd |
| [onViewCreated](#40dc9515ac4ea265) | arg0: android.view.View, arg1: android.os.Bundle | MESSAGING_DASH_SPONSORED_MESSAGING |
| [fetchEuBannerComposeAd](#ff20a045146126f0) | arg0: boolean |  |
| [submitDisinterestFeedbackForSponsoredMessage](#541ea37e9efc25bc) | arg0: com.linkedin.android.pegasus.gen.common.Urn | FEED_DASH_FEEDBACK_FORM |
| [<init>](#a3649ad6bbacf93f) | arg0: com.linkedin.android.messaging.sponsored.disinterest.FeedbackFormTransformer, arg1: com.linkedin.android.messaging.sponsored.SponsoredMessagingRepository, arg2: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg3: java.lang.String, arg4: android.os.Bundle |  |
| [onViewCreated](#7e04ad78cbc37515) | arg0: android.view.View, arg1: android.os.Bundle | voyagerOnboardingDashMemberHandles.56f662a193f5ae2f6883476539a403c1 |
| [createSdkMessageSendItem](#524fb6fba5c59ba2) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: androidx.room.RoomOpenDelegate, arg2: com.linkedin.pemberly.text.AttributedText |  |
| [getHeaders](#4488aff640937300) |  |  |
| [provideMessagingShortcut](#47db7a155411a462) | arg0: android.content.Context, arg1: com.linkedin.android.home.HomeIntent, arg2: com.linkedin.android.infra.navigation.DeeplinkNavigationIntent, arg3: com.linkedin.android.infra.network.I18NManager |  |
| [invoke](#8f16b8836749367e) |  | voyagerMessagingDashCircleInvitations.199ae1dc3c28fff057405489f370eaf4 |
| [getUserVisibleException](#1d2e5f24d89781ed) | arg0: int, arg1: java.lang.Throwable |  |
| [updateMessagingSettings](#fe47518b8e972f20) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.MessagingSettings | MESSAGING_SETTINGS |
| [getHeaders](#f402416ecde72f3f) |  |  |
| [provideMessengerGraphQLClient](#09a341d201462eee) | arg0: com.linkedin.android.infra.graphql.GraphQLUtil |  |
| [getLinkShimmingLink](#87aa3fac8d9aacb4) | arg0: java.lang.String |  |
| [run](#15eda6714b878408) |  |  |
| [formatVideoConferenceErrorDetail](#7e1b1fab563ddaf2) | arg0: java.lang.Throwable |  |
| [onClick](#a5b78b726752672c) | arg0: android.view.View |  |
| [create](#37ce5ad494c3f54f) | arg0: java.lang.String, arg1: java.lang.String |  |
| [shouldOverrideUrlLoading](#40ac9b15c4731950) | arg0: android.webkit.WebView, arg1: java.lang.String |  |
| [startExternalSignInFlow](#bcce33a4762f6f47) |  |  |
| [createVideoMeeting](#71da7a7ecc1dc1f1) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.VirtualMeetingProvider, arg1: boolean, arg2: long, arg3: long, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.gen.common.Urn |  |
| [getProviders](#32c6b350ee79cc56) |  |  |
| [<init>](#7980ab6edce889b8) | arg0: com.linkedin.android.messaging.videomeeting.MessagingCreateVideoMeetingRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.VirtualMeetingProviderType, arg3: boolean, arg4: long, arg5: long, arg6: java.lang.String, arg7: com.linkedin.android.pegasus.gen.common.Urn, arg8: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#a1299de1d91cfba5) |  | MESSAGING_VIDEO_MEETING |
| [<clinit>](#5a5f0a815bc89c55) |  |  |
| [<clinit>](#0f01e4d247ab5640) |  |  |
| [getDataBinder](#95b9b35cddd2f098) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [internalGetViewDataBinding0$9](#86903fd7d73979a6) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding1$9](#3d039fdfa7ab03e0) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [internalGetViewDataBinding2$3](#b0981ed6d5cc5199) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [onClick](#3c6af03edda96eda) | arg0: android.view.View |  |

<a id="6716351aa4249dc5"></a>

## createUri

DEX: `classes5.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/messaging/MessagingRoutes;->createUri(Lcom/linkedin/android/infra/shared/Routes;Ljava/lang/String;Lcom/linkedin/android/messaging/MessagingRoutes$MessagingQueryBuilder;Ljava/lang/String;)Landroid/net/Uri;
```


<a id="74d7936d7f08dce5"></a>

## getConversationAccessCodesRoute

DEX: `classes5.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/messaging/MessagingRoutes;->getConversationAccessCodesRoute(Lcom/linkedin/android/pegasus/gen/common/Urn;Z)Landroid/net/Uri;
```

Central routes: `MESSAGING_CONVERSATIONS`.

<a id="cf084be752988bd9"></a>

## attachViewData

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/attachment/MessagingImageAttachmentPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Model declarations: `Lcom/linkedin/android/messaging/attachment/MessagingImageAttachmentViewData;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://test`.

<a id="6c9da1cdfba1e065"></a>

## handleAwayStatusChangeNetworkResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/away/MessagingAwayStatusFeature;->handleAwayStatusChangeNetworkResponse(Lcom/linkedin/android/architecture/data/Resource;I)V
```


<a id="001354021a33d142"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/away/MessagingAwayStatusPresenter$3;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/marketplaces/servicemarketplace/servicespages/ServicesPagesViewViewData;`, `Lcom/linkedin/android/media/pages/mediaviewer/MediaViewerTagButtonViewData;`, `Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerViewData;`, `Lcom/linkedin/android/messaging/affiliatedmailbox/ConversationListAffiliatedMailboxBottomSheetItemViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/EntityLockupViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/StandardizedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageViewSectionsAffiliatedCompany;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageViewSectionsShowcaseHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/CircleInvitation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MediaSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MediaSectionEntityUnion;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/search/results/services?serviceCategory=`, `https://www.linkedin.com/service-marketplace/create-project?trk=smp_workflow_tracker_top_banner_android`, `https://www.linkedin.com/services/page/`.

<a id="dbf5db4aaaf320ce"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/away/MessagingAwayStatusPresenter$5;-><init>(Lcom/linkedin/android/messaging/away/MessagingAwayStatusPresenter;Lcom/linkedin/android/litrackinglib/metric/Tracker;[Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/124627`.

<a id="632775b93b29c816"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/away/MessagingAwayStatusPresenter$5;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/124627`.

<a id="51def717b5868d58"></a>

## saveChanges

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/away/MessagingAwayStatusPresenter;->saveChanges(Lcom/linkedin/android/messaging/away/MessagingAwayStatusViewData;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `resourceKey` | `valueOf(field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AwayStatus;->entityUrn Lcom/linkedin/android/pegasus/gen/common/Urn;)` | Unknown |

Persisted queries: `voyagerMessagingDashAwayStatusV2.1f4481f6520fcf9ac74cd8451b486b7c`.
Response fields: `deleteMessagingDashAwayStatusV2`.
Model declarations: `Lcom/linkedin/android/messaging/away/MessagingAwayStatusViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AwayStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AwayStatusForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AwayStatusForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AwayStatusForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="09872c26cf272b6d"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/away/MessagingAwayStatusRepositoryImpl$getAwayStatus$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="a5b623c652ea6254"></a>

## getAwayStatus

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/away/MessagingAwayStatusRepositoryImpl;->getAwayStatus(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Persisted queries: `voyagerMessagingDashAwayStatusV2.b08e166509d0a8212cefecc3e737377b`.
Response fields: `messagingDashAwayStatusV2ByMember`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AwayStatus;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="83ab42de1258ca0e"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/cache/MessagingAsyncFetchCache$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Central routes: `MESSAGING_DASH_NUDGE`.
Model declarations: `Lcom/linkedin/android/messaging/people/MessagingPersonViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/messagecards/MarketplaceProjectMessageCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AdExperienceWithinMessagingInboxType;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/premium/PremiumUpsellChannel;`. See the model inventory for field types.

<a id="34c1d6263df3b46f"></a>

## markCirclesInvitationAsRead

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/circles/MessagingCirclesInvitationFeature;->markCirclesInvitationAsRead(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/CircleInvitation;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/CircleInvitation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/CircleInvitationForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/CircleInvitationForUpdateWithId$Builder;`. See the model inventory for field types.

<a id="770e6f475138d2d5"></a>

## updateCirclesInvitationViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/circles/MessagingCirclesInvitationFeature;->updateCirclesInvitationViewData()V
```


<a id="d079d7ae6bd37f78"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/circles/waitlist/MessagingCirclesWaitListConfirmationFragment$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6216381`.

<a id="f45adcf9c2bc8e0c"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/compose/ComposeFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```


<a id="45e331ae33b98d83"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/compose/ComposeFeature$$ExternalSyntheticLambda2;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/messaging/compose/ComposeFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="a3bf2cef1218747a"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/compose/ComposeFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/messaging/compose/ComposeFeature$FetchSuggestedRecipientArguments;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingTypeaheadType;`. See the model inventory for field types.

<a id="b5884886bce40748"></a>

## access$100

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/compose/ComposeFeature;->access$100(Lcom/linkedin/android/messaging/compose/ComposeFeature;Lcom/linkedin/android/messaging/compose/ComposeFeature$FetchSuggestedRecipientArguments;)Landroidx/lifecycle/LiveData;
```


<a id="950e83154b5ab2c0"></a>

## getProfile

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/compose/ComposeFeature;->getProfile(Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="fd47f29876e71a4c"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/connectconversation/MessagingConnectConversationBottomSheet;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="b524ef3e2c51e855"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationlist/ConversationListFeatureImpl$messagingSettingsFlow_delegate$lambda$0$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="0acf39e6b857fabf"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationlist/ConversationListSdkFeatureImpl$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Persisted queries: `voyagerMessagingDashConversationNudges.b3752e082f368bf822393a6312a3153c`.
Response fields: `messagingDashConversationNudgesAll`.
Model declarations: `Lcom/linkedin/android/messenger/data/model/MailboxConfig;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/ConversationNudge;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c69ea1ce3787e022"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationlist/ConversationListSdkFeatureImpl$isLoadingMoreFlow_delegate$lambda$0$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="8f375097f568f313"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationlist/ConversationListSdkFeatureImpl$isRefreshingFlow_delegate$lambda$0$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="b5935765f7b0d57e"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationlist/ConversationListSdkFeatureImpl$special$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="cbf8131302f06c71"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationlist/ConversationListSdkFeatureImpl$special$$inlined$map$2$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="9141213fa904f0d0"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/conversationlist/MessagingConversationListOverflowBottomSheetFragment$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `/mypreferences/m/categories/privacy`, `https://www.linkedin.com/sales/messages`.

<a id="1d7c2594dbc27d9b"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/conversationlist/MessagingConversationListOverflowBottomSheetFragment$2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/recruiter/mailbox`.

<a id="094f48de3e5a1b05"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/conversationlist/MessagingSmartFeaturesPromptFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1431517`.

<a id="e591a9b9ee0cecab"></a>

## attachViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/conversationlist/presenter/FocusedInboxOptInOptOutBannerPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a1431517`.

<a id="383681d2a2bf5770"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/conversationlist/presenter/FocusedInboxSecondaryPreviewBannerPresenter$attachViewData$1;->onClick(Landroid/view/View;)V
```

Central routes: `MESSAGING_DASH_SECONDARY_INBOX`.

<a id="17d22621bdd2992f"></a>

## attachViewData

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/conversationlist/presenter/pillinbox/PillInboxAppBarPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```


<a id="5a46e17598a836f6"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationsearch/MessagingSearchSdkFeature$special$$inlined$filter$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="79312d87e7cf4a1f"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationsearch/MessagingSearchSdkFeature$special$$inlined$filter$2$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="0083404d2a58c1a7"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationsearch/MessagingSearchSdkFeature$special$$inlined$filter$3$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="8d806f74380d3f10"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationsearch/MessagingSearchSdkFeature$special$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="91a8d0dfc728aa8b"></a>

## collect

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationsearch/MessagingSearchSdkFeature$special$$inlined$map$1;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="0b2b26a100a8ef39"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationsearch/MessagingSearchSdkFeature$special$$inlined$map$2$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="84607e58bc38ee13"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/conversationsearch/MessagingSearchSdkFeature$special$$inlined$map$3$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="9ae697eaa9c84a38"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/courier/ComposeViewContextDelegate$fetchComposeViewContext$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="143f75c888d4d801"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/courier/ComposeViewContextDelegate$special$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="383477ecbefd06f3"></a>

## collect

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/courier/ComposeViewContextDelegate$special$$inlined$map$1;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="b937c8b31c2eb68e"></a>

## getConferenceClientLiveData

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/directcalling/ConferenceClientHelper;->getConferenceClientLiveData(Lcom/linkedin/android/pegasus/gen/common/Urn;ZZ)Landroidx/lifecycle/LiveData;
```


<a id="f48278485642fdec"></a>

## fetchVideoConferenceAccessToken

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/directcalling/MessagingVideoConferenceFeature;->fetchVideoConferenceAccessToken()Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/messaging/directcalling/MessagingVideoConferenceFeature;`. See the model inventory for field types.

<a id="692062b44237de59"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/directcalling/MessagingVideoConferenceFragment$$ExternalSyntheticLambda3;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/ConversationVideoConferenceAccess;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="e226f1a5b6f8e5b4"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/directcalling/PostCallFeedbackBottomSheetFragment$$ExternalSyntheticLambda2;->onClick(Landroid/view/View;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conferenceUrn` | `register:v8` | Unknown |
| `feedbackTimeMillis` | `register:v14` | Unknown |
| `rating` | `register:v15` | Unknown |
| `seekerMemberUrn` | `register:v10` | Unknown |
| `recruiterUrn` | `register:v3` | Unknown |
| `messagingThreadUrn` | `register:v4` | Unknown |
| `freeformFeedback` | `register:v5` | Unknown |
| `tags` | `register:v6` | Unknown |
| `mobileContext` | `register:v2` | Unknown |

Persisted queries: `voyagerNotificationsDashDirectConnectFeedback.b0702fa233b8f050cef900b41ed47d1e`.
Response fields: `doSubmitPostCallFeedbackNotificationsDashDirectConnectFeedback`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/MobileAppState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/MobileConnectionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/notifications/MobileContextForInput$Builder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="0839ed0e7f62ed96"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/directcalling/RecruiterAudioConferenceFragment$$ExternalSyntheticLambda12;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/ConversationVideoConferenceAccess;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="0399e5f4fd254168"></a>

## prewarmAccessToken

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/directcalling/RecruiterCallSessionManagerImpl;->prewarmAccessToken(JLcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;)V
```


<a id="bddd5e1e3e2e7a45"></a>

## sendRingingAckWithRetry

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/directcalling/RecruiterCallSessionManagerImpl;->sendRingingAckWithRetry(ILjava/lang/String;)V
```


<a id="0e53ffbeb7a60ee5"></a>

## fetchFeedUpdate

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/feed/MessagingFeedUpdatePresenterCreator;->fetchFeedUpdate(Lcom/linkedin/android/messaging/messagelist/MessagingFeedUpdateFeature;Lcom/linkedin/android/messaging/feed/MessagingFeedUpdateViewData;Landroidx/lifecycle/MediatorLiveData;Lcom/linkedin/android/architecture/feature/FeatureViewModel;)V
```

Model declarations: `Lcom/linkedin/android/messaging/feed/MessagingFeedUpdateViewData;`. See the model inventory for field types.

<a id="df4b2c96ea1adda1"></a>

## canAccessInMailAndGenerativeAI

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/generativemessagecompose/MessagingComposeGAIFeature;->canAccessInMailAndGenerativeAI()Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccessType;`. See the model inventory for field types.

<a id="d98c839c5ab26a62"></a>

## fetchPremiumGeneratedMessageQueryContextBasedMessage

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/generativemessagecompose/MessagingComposeGAIFeature;->fetchPremiumGeneratedMessageQueryContextBasedMessage(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGeneratedMessageQueryContextForInput;I)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `queryContext` | `register:v7` | Unknown |

Persisted queries: `voyagerMessagingDashPremiumGeneratedMessages.700f6b9808e088cf53dc013c31dde09c`.
Response fields: `doGenerateMessageMessagingDashPremiumGeneratedMessages`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGeneratedMessage;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="4f56a986a837dcbb"></a>

## fetchUpdatedMessageForRefinementOption

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/generativemessagecompose/MessagingComposeGAIFeature;->fetchUpdatedMessageForRefinementOption(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGeneratedMessageRefinementType;Ljava/lang/String;I)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `originalMessage` | `register:v6` | Unknown |
| `recipientProfileUrn` | `register:v7` | Unknown |
| `refineOption` | `register:v8` | Unknown |
| `trackingId` | `register:v10` | Unknown |

Persisted queries: `voyagerPremiumDashGAIMessages.c4ef1379513f6d083861b107b0807367`.
Response fields: `doRefineMessagePremiumDashGAIMessages`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/PremiumGAIMessage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/PremiumGAIMessageRefinementOptionForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/PremiumGAIMessageRefinementType$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/RefinementUseCase;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="e8dc74ce9589753b"></a>

## getMessagingIntentsLiveData

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/generativemessagecompose/MessagingComposeGAIFeature;->getMessagingIntentsLiveData(Ljava/lang/String;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `contextUrn` | `register:v6` | Unknown |
| `recipientProfileUrn` | `register:v7` | Unknown |

Persisted queries: `voyagerMessagingDashPremiumGeneratedMessageIntents.61dab94fd04a9072031bc9dff839d451`.
Response fields: `messagingDashPremiumGeneratedMessageIntentsByMember`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/PremiumGeneratedMessageIntentsModule;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="d365a901b9806a3b"></a>

## getRewriteWithAIOptionsModule

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/generativemessagecompose/MessagingComposeGAIFeature;->getRewriteWithAIOptionsModule(Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `recipientProfileUrn` | `parameter:arg0` | Unknown |
| `refinementUseCase` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/RefinementUseCase;->MESSAGE Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/RefinementUseCase;` | Unknown |

Persisted queries: `voyagerPremiumDashRefinementOptionsModule.442291ba93c0386d4e6a16323b4b6ab2`.
Response fields: `premiumDashRefinementOptionsModuleByRefinementOptionsModule`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/RefinementOptionsModule;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/gai/RefinementUseCase;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="2328c6a66d064762"></a>

## onLoadWithArgument

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/groupchatdetail/MessagingGroupChatDetailFeature$createConversationArgumentLiveData$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```


<a id="2df7518981675d34"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/groupchatdetail/MessagingGroupChatDetailFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/messaging/groupchatdetail/GroupConversationDetailHeaderTransformer;Lcom/linkedin/android/messaging/groupchatdetail/GroupConversationDetailParticipantsTransformer;Lcom/linkedin/android/messaging/groupchatdetail/GroupConversationDetailAddPeopleHeaderTransformer;Lcom/linkedin/android/messaging/groupchatdetail/GroupConversationDetailsLearnMoreTransformer;Lcom/linkedin/android/infra/transformer/ErrorPageTransformer;Lcom/linkedin/android/messaging/repo/MessagingSdkRepository;Lcom/linkedin/android/messaging/repo/MessagingPeopleRepository;Lcom/linkedin/android/messaging/groupchatdetail/GroupChatsAddPeopleTypeaheadBundleFactory;Lcom/linkedin/android/messaging/repo/LinkToChatRepository;Lcom/linkedin/android/infra/savedstate/SavedState;Landroid/os/Bundle;)V
```


<a id="e9f96f27039104db"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/harmfulcontentdetection/MessagingHarmfulContentDetectionPresenter$onBind$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/mypreferences/d/settings/detect-harmful-content`.

<a id="d3085e67ecf7beeb"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/inmail/MessageInmailComposeFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/messagecards/MarketplaceProjectMessageCard;`. See the model inventory for field types.

<a id="2f472302846f8eed"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/inmail/MessagingInMailComposeSdkFeature$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="f97e42c14da861e0"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/inmail/MessagingInMailComposeSdkFeature$deleteDraftConversation$1$invokeSuspend$$inlined$filter$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="5e890f00f96975de"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/interactivemessagingcomponent/InteractiveMessagingComponentRepositoryImpl$fetch$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="c18c0d633aec1088"></a>

## getInteractiveMessagingComponentsFlow

DEX: `classes5.dex`. Return: `kotlinx.coroutines.flow.StateFlow`.

```text
Lcom/linkedin/android/messaging/interactivemessagingcomponent/InteractiveMessagingComponentsDelegateImpl;->getInteractiveMessagingComponentsFlow(Lkotlinx/coroutines/CoroutineScope;)Lkotlinx/coroutines/flow/StateFlow;
```

Persisted queries: `voyagerMessagingDashInteractiveMessagingComponents.69b036936eb223dacaba14cb29aa57e1`.
Response fields: `messagingDashInteractiveMessagingComponentsByComponentType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/InteractiveMessagingComponent;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="5ba6b858b47c48db"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/kindnessreminder/MessagingKindnessReminderPresenter$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/legal/professional-community-policies`.

<a id="a4c23ff0b84c69ce"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/media/MessagingMediaCreationUtils;-><clinit>()V
```


<a id="194e9332542fa50f"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListBannerHelperImpl$premiumBrandingBannerFlow_delegate$lambda$0$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="d902f26334f0520a"></a>

## collect

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListBannerHelperImpl$premiumBrandingBannerFlow_delegate$lambda$0$$inlined$map$1;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="ec12a874fd84595e"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListConnectionInvitationFeatureHelper$InvitationActionEvent;-><clinit>()V
```


<a id="85aa554b5180587c"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFeature$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="e673abcd15f9fa86"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFeature$$ExternalSyntheticLambda15;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/messagecards/MarketplaceProjectMessageCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/projects/MarketplaceProjectAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/referrals/InviteeReferralCoupon;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/referrals/InviteeReferralCouponResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/referrals/InviteeReferralCouponResultUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetVisibility;`. See the model inventory for field types.

<a id="8a2a5444ddaa20a4"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFeature$messagesFlow_delegate$lambda$0$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="b7653ee0ae64904b"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFeature$networkRefreshCompleteStateFlow_delegate$lambda$0$$inlined$filter$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="db3a2be3830440b0"></a>

## onEvent

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFragment$$ExternalSyntheticLambda51;->onEvent(Ljava/lang/Object;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `memberUrn` | `valueOf(getSelfDashProfileUrn(field:Lcom/linkedin/android/messaging/premiumreferral/PremiumReferralCouponRepository;->memberUtil Lcom/linkedin/android/infra/shared/MemberUtil;))` | Unknown |
| `inviteeUrn` | `toString(register:v5)` | Unknown |
| `referralType` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/referrals/ReferralType;->PREMIUM Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/referrals/ReferralType;` | Unknown |
| `upsellOrderOrigin` | `premium_referrals_messaging_quick_reply` | Unknown |

Persisted queries: `voyagerPremiumDashPremiumReferralsFlow.a8c7edd25547d84bb59fb04baabca7b6`.
Response fields: `doGenerateInviteeReferralCouponPremiumDashPremiumReferralsFlow`.
Model declarations: `Lcom/linkedin/android/messaging/busevents/QuickReplySelectEvent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/referrals/InviteeReferralCouponResult;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/referrals/ReferralType;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessagingParticipant;`. See the model inventory for field types.

<a id="344f1480913516fa"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFragment$$ExternalSyntheticLambda6;->onChanged(Ljava/lang/Object;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `valueOf(register:v5)` | Unknown |

Persisted queries: `voyagerIdentityDashProfiles.a9514b13fbbe46d365e1b7f8871360dc`.
Response fields: `identityDashProfilesById`.
Model declarations: `Lcom/linkedin/android/messaging/messagelist/MessageListFragment;`, `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/messenger/data/model/MessageItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewFooter;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewFooterType;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation;`, `Lcom/linkedin/android/pegasus/gen/messenger/ConversationState;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessagingParticipant;`. See the model inventory for field types.

<a id="4c6675a6d4ce7fb3"></a>

## onEvent

DEX: `classes5.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFragment$1;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/messaging/messagelist/MessagingMessageLongPressActionHelper$ForwardAction$File;`, `Lcom/linkedin/android/messaging/messagelist/MessagingMessageLongPressActionHelper$ForwardAction$Image;`, `Lcom/linkedin/android/messaging/messagelist/MessagingMessageLongPressActionHelper$ShareAction$File;`, `Lcom/linkedin/android/messaging/messagelist/MessagingMessageLongPressActionHelper$ShareAction$Image;`, `Lcom/linkedin/android/messenger/data/model/MessageItem;`, `Lcom/linkedin/android/pegasus/gen/messenger/FileAttachment;`, `Lcom/linkedin/android/pegasus/gen/messenger/MemberParticipantInfo;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessagingParticipant;`, `Lcom/linkedin/android/pegasus/gen/messenger/ParticipantTypeUnion;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://test`.

<a id="8afabc1a7e61be75"></a>

## access$2000

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFragment;->access$2000(Lcom/linkedin/android/messaging/messagelist/MessageListFragment;Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;Z)V
```

Central routes: `PROFILE`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/mypreferences/m/read-receipts`, `/psettings/seen-receipts`.

<a id="9ee6224887ec25a4"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/messenger/data/model/MailboxConfig;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`. See the model inventory for field types.

<a id="f96dc566100d308b"></a>

## sendSdkMessageUpdates

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageListFragment;->sendSdkMessageUpdates(Lcom/linkedin/android/messaging/messagesend/KeyboardMessageSendData;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/RecruiterInMailCandidateReplyMessageCreate;)V
```

Central routes: `MESSAGING_DASH_THIRD_PARTY_MEDIA`.
Model declarations: `Lcom/linkedin/android/messaging/keyboard/MessageKeyboardFeature;`, `Lcom/linkedin/android/messaging/messagesend/KeyboardMessageSendData;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/messenger/ConversationFeature;`, `Lcom/linkedin/android/pegasus/gen/messenger/ExternalMedia;`, `Lcom/linkedin/android/pegasus/gen/pemberly/text/Entity;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile$Builder;`. See the model inventory for field types.

<a id="601f3acb785b9e94"></a>

## fetch

DEX: `classes5.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/messaging/messagelist/MessageStoryFeature$1;->fetch(Ljava/lang/Object;)Landroidx/lifecycle/MediatorLiveData;
```


<a id="fa1adf495a99c98b"></a>

## fetch

DEX: `classes5.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/messaging/messagelist/MessagingMarketplaceCardFeature$1;->fetch(Ljava/lang/Object;)Landroidx/lifecycle/MediatorLiveData;
```


<a id="d5c53d9c82f42bc0"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/messagelist/MessagingMessageLSSDialogHelper$cancelClickListener$1;->onClick(Landroid/view/View;)V
```

Central routes: `MESSAGING_DASH_SALE_MESSAGING`.
Model declarations: `Lcom/linkedin/android/messaging/messagelist/MessagingMessageLSSDialogHelper;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="a2a2e465bc776da8"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/messagerequest/MessageRequestListFeature$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="0beccf281f6c546a"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/multisend/MessagingMultisendComposeFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/messenger/data/repository/ConversationReadRepository;Lcom/linkedin/android/messenger/data/repository/MessageWriteRepository;Lcom/linkedin/android/messaging/multisend/MessagingMultisendSendBannerTransformer;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/messaging/repo/sdk/VoyagerMailboxConfigProvider;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/feed/framework/repo/update/UpdateRepository;Lcom/linkedin/android/profile/components/ProfileRepository;Lcom/linkedin/android/rumclient/RumSessionProvider;Lkotlin/coroutines/CoroutineContext;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`. See the model inventory for field types.

<a id="b373c41fa92b54db"></a>

## onBind

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/multisend/MessagingMultisendComposeFooterPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/messaging/multisend/MessagingMultisendComposeFeature;`. See the model inventory for field types.

<a id="01c097f5e69c041f"></a>

## fetchRecipientSuggestionAndSaveToCacheIfNecessary

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/multisend/MessagingSendPrivatelyHelperImpl;->fetchRecipientSuggestionAndSaveToCacheIfNecessary()V
```


<a id="21d54b9208ba6388"></a>

## onSuggestedRecipientResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/multisend/MessagingSendPrivatelyHelperImpl;->onSuggestedRecipientResponse(Lcom/linkedin/android/architecture/data/Resource;)V
```


<a id="369fa0624d91495a"></a>

## onCreate

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/presence/PresenceOnboardingFragment;->onCreate(Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `/mysettings-api/settingsApiSettings/showMessagingPresenceStatus`, `/psettings/presence/update-presence-settings`.

<a id="e6af50f85812c031"></a>

## makeDashBootstrapRequest

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/presence/PresenceStatusManagerImpl;->makeDashBootstrapRequest(Ljava/util/ArrayList;Lcom/linkedin/android/coach/CoachChatRepository$1$$ExternalSyntheticLambda0;Landroidx/collection/ArrayMap;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrns` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMessagingDashPresenceStatuses.34c0f44afe125266917222d1b89873b1`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/presence/PresenceStatus;`. See the model inventory for field types.

<a id="a6c27b71a119a3fb"></a>

## mapToBatchGet

DEX: `classes5.dex`. Return: `com.linkedin.android.pegasus.gen.batch.BatchGet`.

```text
Lcom/linkedin/android/messaging/presence/PresenceStatusManagerImpl;->mapToBatchGet(Lcom/linkedin/android/graphqldatamanager/GraphQLResponse;Ljava/util/ArrayList;)Lcom/linkedin/android/pegasus/gen/batch/BatchGet;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/batch/BatchGet$Builder;`. See the model inventory for field types.

<a id="a38d5f87b89e4045"></a>

## observeAsLiveData

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/realtime/SduiMessagingRealtimeManagerImpl;->observeAsLiveData(Ljava/util/ArrayList;)Landroidx/lifecycle/LiveData;
```


<a id="4ce460bad7a34da6"></a>

## fetchDashComposeOption

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/ComposeOptionsRepositoryImpl;->fetchDashComposeOption(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="11db57dd6bf14439"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/ComposeRepository$2;-><init>(Lcom/linkedin/android/messaging/repo/ComposeRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="0ea48a7c0f7f55a2"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/messaging/repo/ComposeRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `secondDegreeConnectionUrn` | `toString(register:v4)` | Unknown |
| `potentialConnectionUrn` | `toString(field:Lcom/linkedin/restli/common/EmptyRecord;->BUILDER Lcom/linkedin/restli/common/EmptyRecordBuilder;)` | Unknown |

Persisted queries: `voyagerMessagingDashRecipientSuggestions.222b93ef5e11339b69e252b56d4e1b09`, `voyagerMessagingDashRecipientSuggestions.dc70b3c4806e2952e99709337c6dbd53`.
Response fields: `messagingDashRecipientSuggestionsByPrioritizedConnection`, `messagingDashRecipientSuggestionsBySecondDegreeConnection`.
Model declarations: `Lcom/linkedin/android/messaging/repo/ComposeRepository$2;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/SuggestedRecipientList;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="7753c78e4c31c03a"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/ComposeRepository$3;-><init>(Lcom/linkedin/android/messaging/repo/ComposeRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/util/List;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="e88c3e2588a50b55"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/ComposeRepository$3;-><init>(Lcom/linkedin/android/messaging/repo/ComposeRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f7cfe6cd011a85c1"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/messaging/repo/ComposeRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="8aff25095e8b781a"></a>

## fetchDashSelectedRecipients

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/ComposeRepository;->fetchDashSelectedRecipients(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/List;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="f9b3417cc85c46f7"></a>

## fetchDashSelectedRecipientsWithoutVerification

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/ComposeRepository;->fetchDashSelectedRecipientsWithoutVerification(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/List;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Landroidx/lifecycle/LiveData;
```


<a id="b06900c2aabf2d6e"></a>

## fetchSuggestionByPrioritizedConnection

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/ComposeRepository;->fetchSuggestionByPrioritizedConnection(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="f483d539188ba935"></a>

## fetchComposeViewContext

DEX: `classes5.dex`. Return: `kotlinx.coroutines.flow.Flow`.

```text
Lcom/linkedin/android/messaging/repo/ComposeViewContextRepositoryImpl;->fetchComposeViewContext(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeOptionType;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Ljava/lang/String;)Lkotlinx/coroutines/flow/Flow;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `recipients` | `parameter:arg1` | Unknown |
| `type` | `parameter:arg2` | Unknown |
| `contextEntityUrn` | `register:v8` | Unknown |
| `screenContext` | `register:v10` | Unknown |

Persisted queries: `voyagerMessagingDashComposeViewContexts.538d5e1bb70b9d4911a21ff601613e9c`.
Response fields: `messagingDashComposeViewContextsByRecipients`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewContext;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3333c64c74aa5e62"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/ConversationsRepository$2;-><init>(Lcom/linkedin/android/careers/launchpad/UpdateProfileRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="24e707f72b21b5eb"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/ConversationsRepository$2;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="b59e57218fe8a1fd"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/ConversationsRepository$2;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="b93e6ac02f73ac59"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/ConversationsRepository$2;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="a65078a137bee8c2"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/ConversationsRepository$2;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="57aacc773ca9ca5b"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/messaging/repo/ConversationsRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `CONTENT_CREATION_DASH_EXTERNAL_URL_PREVIEW`, `IDENTITY_NORMALIZED_PROFILES`, `PROFILE`, `PROFILE_DASH`, `RELATIONSHIPS_DASH_COHORTS`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ExternalUrlPreview;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryCohortViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/deco/identity/normalizedprofile/shared/ApplicantProfile;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/profile/actions/ProfileActions;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/pegasus/merged/gen/documentmanifest/ImageManifest;`, `Lcom/linkedin/android/pegasus/merged/gen/documentmanifest/MasterManifest;`. See the model inventory for field types.

<a id="ba6d244e85b18027"></a>

## fetchLeadGenForm

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/FeedLeadGenFormRepository;->fetchLeadGenForm(Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/LiveData;
```


<a id="96d60ef9eef30117"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/LinkToChatRepository$3;-><init>(Lcom/linkedin/android/datamanager/DataManager;Landroid/net/Uri;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="a7ac2e23f1ba3e06"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/LinkToChatRepository$3;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Landroid/net/Uri;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="b524e4e7a7a4e8d7"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/messaging/repo/LinkToChatRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/messaging/ConversationAccessCode;`. See the model inventory for field types.

<a id="8fdc6486bf07e563"></a>

## sendMessage

DEX: `classes5.dex`. Return: `kotlinx.coroutines.flow.Flow`.

```text
Lcom/linkedin/android/messaging/repo/MessageSenderRepositoryImpl;->sendMessage(Lcom/linkedin/android/messaging/event/MessageSenderInput;)Lkotlinx/coroutines/flow/Flow;
```

Model declarations: `Lcom/linkedin/android/messaging/event/MessageSenderInput;`, `Lcom/linkedin/android/messaging/repo/MessageSenderRepositoryImpl;`. See the model inventory for field types.

<a id="a9d4621173aa18ef"></a>

## fetchFeatureAccess

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/MessagingPremiumFeatureRepository;->fetchFeatureAccess(Ljava/util/List;)Landroidx/lifecycle/LiveData;
```


<a id="effda5e6fbf641ae"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/MessagingRealTimeManager;-><init>()V
```

Response fields: `doDecorateRealtimeSecondaryInboxPreviewBannerV2MessagingDashRealtimeDecoration`.
Model declarations: `Lcom/linkedin/android/messaging/repo/MessagingRealTimeManager;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/SecondaryInboxPreviewBannerBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="819ac8ef4852d92d"></a>

## emit

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/repo/MessagingSdkRepository$addCategory$$inlined$map$1$2;->emit(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/messenger/data/model/MessageItem;`, `Lcom/linkedin/android/messenger/data/realtime/MessengerRealtimeEvent$ConversationDelete;`, `Lcom/linkedin/android/messenger/data/realtime/MessengerRealtimeEvent$ConversationUpdate;`, `Lcom/linkedin/android/messenger/data/realtime/MessengerRealtimeEvent$MessageUpdate;`, `Lcom/linkedin/android/messenger/data/realtime/MessengerRealtimeEvent$RealtimeSeenReceipt;`, `Lcom/linkedin/android/messenger/data/realtime/MessengerRealtimeEvent$TypingIndicator;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation;`, `Lcom/linkedin/android/pegasus/gen/messenger/ConversationContentMetadata;`, `Lcom/linkedin/android/pegasus/gen/messenger/MemberParticipantInfo;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessagingParticipant;`, `Lcom/linkedin/android/pegasus/gen/messenger/ParticipantTypeUnion;`, `Lcom/linkedin/android/pegasus/gen/messenger/RealtimeTypingIndicator;`, `Lcom/linkedin/android/pegasus/gen/messenger/SeenReceipt;`. See the model inventory for field types.

<a id="5b58dcfb61163713"></a>

## collect

DEX: `classes7.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/repo/MessagingSdkRepository$addCategory$$inlined$map$1;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="f87fd549b7ed8262"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/repo/RecipientSuggestionRepository$1;-><init>(Lcom/linkedin/android/messaging/repo/RecipientSuggestionRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="4eb480c3858e614a"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/messaging/repo/RecipientSuggestionRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="f3d3968b4dcf73d9"></a>

## fetchDashSuggestedRecipientList

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/RecipientSuggestionRepository;->fetchDashSuggestedRecipientList(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="5c2b38f0305301ee"></a>

## fetchDashSuggestedRecipientsWithoutVerification

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/RecipientSuggestionRepository;->fetchDashSuggestedRecipientsWithoutVerification(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="dec3cf0d13710017"></a>

## fetchTypeahead

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/repo/RecipientSuggestionRepository;->fetchTypeahead(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="66dcd33a4e852baf"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/repo/circles/MessagingCirclesRepository$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `doAcceptMessagingDashCircleInvitations` | `register:v4` | Unknown |

Persisted queries: `voyagerMessagingDashCircleInvitations.46ad5ebffb0893775eb31e237db4e608`, `voyagerMessagingDashCircleInvitations.8d62073f6cfba11a4579f1f514e2b3cd`.
Response fields: `doAcceptMessagingDashCircleInvitations`, `doDeclineMessagingDashCircleInvitations`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="40dc9515ac4ea265"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/sponsored/SponsoredMessagingCreateConversationFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Central routes: `MESSAGING_DASH_SPONSORED_MESSAGING`.
Model declarations: `Lcom/linkedin/android/messaging/sponsored/SponsoredMessagingCreateConversationBundle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/ConversationCreateResponse;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="ff20a045146126f0"></a>

## fetchEuBannerComposeAd

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/sponsored/SponsoredMessagingEuBannerAdFeature;->fetchEuBannerComposeAd(Z)V
```


<a id="541ea37e9efc25bc"></a>

## submitDisinterestFeedbackForSponsoredMessage

DEX: `classes5.dex`. Return: `kotlinx.coroutines.flow.Flow`.

```text
Lcom/linkedin/android/messaging/sponsored/SponsoredMessagingRepository;->submitDisinterestFeedbackForSponsoredMessage(Lcom/linkedin/android/pegasus/gen/common/Urn;)Lkotlinx/coroutines/flow/Flow;
```

Central routes: `FEED_DASH_FEEDBACK_FORM`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="a3649ad6bbacf93f"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/sponsored/disinterest/SponsoredMessagingDisinterestFeature;-><init>(Lcom/linkedin/android/messaging/sponsored/disinterest/FeedbackFormTransformer;Lcom/linkedin/android/messaging/sponsored/SponsoredMessagingRepository;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;)V
```


<a id="7e04ad78cbc37515"></a>

## onViewCreated

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/stubprofile/StubProfileSdkDialogFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Persisted queries: `voyagerOnboardingDashMemberHandles.56f662a193f5ae2f6883476539a403c1`.
Response fields: `onboardingDashMemberHandlesByCriteria`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/MemberHandle;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="524fb6fba5c59ba2"></a>

## createSdkMessageSendItem

DEX: `classes5.dex`. Return: `com.linkedin.android.messenger.data.model.MessageSendItem$Media`.

```text
Lcom/linkedin/android/messaging/util/MediaItemUtil;->createSdkMessageSendItem(Lcom/linkedin/android/pegasus/gen/common/Urn;Landroidx/room/RoomOpenDelegate;Lcom/linkedin/pemberly/text/AttributedText;)Lcom/linkedin/android/messenger/data/model/MessageSendItem$Media;
```

Model declarations: `Lcom/linkedin/android/messaging/attachment/PendingAttachment$Video;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/ProgressiveDownloadMetadata;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/Resolution$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/Thumbnail$Builder;`. See the model inventory for field types.

<a id="4488aff640937300"></a>

## getHeaders

DEX: `classes5.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/messaging/util/MessagingApplicationModule$$ExternalSyntheticLambda0;->getHeaders()Ljava/util/Map;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/GraphQLQueryParams$Builder;`. See the model inventory for field types.

<a id="47db7a155411a462"></a>

## provideMessagingShortcut

DEX: `classes5.dex`. Return: `android.content.pm.ShortcutInfo`.

```text
Lcom/linkedin/android/messaging/util/MessagingApplicationModule;->provideMessagingShortcut(Landroid/content/Context;Lcom/linkedin/android/home/HomeIntent;Lcom/linkedin/android/infra/navigation/DeeplinkNavigationIntent;Lcom/linkedin/android/infra/network/I18NManager;)Landroid/content/pm/ShortcutInfo;
```


<a id="8f16b8836749367e"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messaging/util/MessagingCachedLixImpl$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Persisted queries: `voyagerMessagingDashCircleInvitations.199ae1dc3c28fff057405489f370eaf4`.
Response fields: `messagingDashCircleInvitationsAll`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/CircleInvitation;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a426517`.

<a id="1d2e5f24d89781ed"></a>

## getUserVisibleException

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/messaging/util/MessagingErrorStateUtil;->getUserVisibleException(ILjava/lang/Throwable;)Ljava/lang/String;
```


<a id="fe47518b8e972f20"></a>

## updateMessagingSettings

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/util/MessagingSettingsHelperImpl;->updateMessagingSettings(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingSettings;)Landroidx/lifecycle/LiveData;
```

Central routes: `MESSAGING_SETTINGS`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="f402416ecde72f3f"></a>

## getHeaders

DEX: `classes5.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/messaging/util/MessengerSdkModule$$ExternalSyntheticLambda0;->getHeaders()Ljava/util/Map;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/GraphQLQueryParams$Builder;`. See the model inventory for field types.

<a id="09a341d201462eee"></a>

## provideMessengerGraphQLClient

DEX: `classes5.dex`. Return: `com.linkedin.android.messenger.data.graphql.MessengerGraphQLClient`.

```text
Lcom/linkedin/android/messaging/util/MessengerSdkModule;->provideMessengerGraphQLClient(Lcom/linkedin/android/infra/graphql/GraphQLUtil;)Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;
```


<a id="87aa3fac8d9aacb4"></a>

## getLinkShimmingLink

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/messaging/util/RichTextUtils;->getLinkShimmingLink(Ljava/lang/String;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/safety/go`.

<a id="15eda6714b878408"></a>

## run

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/util/ShowPNotificationUtil$$ExternalSyntheticLambda0;->run()V
```

Model declarations: `Lcom/linkedin/android/premium/uam/chooser/PremiumSurveyQuestionViewData;`. See the model inventory for field types.

<a id="7e1b1fab563ddaf2"></a>

## formatVideoConferenceErrorDetail

DEX: `classes5.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/messaging/utils/VirtualMeetingUtil;->formatVideoConferenceErrorDetail(Ljava/lang/Throwable;)Ljava/lang/String;
```


<a id="a5b78b726752672c"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingActionPresenter$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingActionPresenter$1;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProviderAuthInfo;`. See the model inventory for field types.

<a id="37ce5ad494c3f54f"></a>

## create

DEX: `classes5.dex`. Return: `com.linkedin.android.messaging.videomeeting.MessagingCreateVideoMeetingConnectBundleBuilder`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingConnectBundleBuilder;->create(Ljava/lang/String;Ljava/lang/String;)Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingConnectBundleBuilder;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/messaging`.

<a id="40ac9b15c4731950"></a>

## shouldOverrideUrlLoading

DEX: `classes5.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingConnectFragment;->shouldOverrideUrlLoading(Landroid/webkit/WebView;Ljava/lang/String;)Z
```

Path/URL literals (presence does not prove endpoint use): `https://accounts.google.com/o/oauth2/v2/auth`.

<a id="bcce33a4762f6f47"></a>

## startExternalSignInFlow

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingConnectFragment;->startExternalSignInFlow()V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/uas/login?fromSignIn=true&session_redirect=`.

<a id="71da7a7ecc1dc1f1"></a>

## createVideoMeeting

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingFeature;->createVideoMeeting(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;ZJJLjava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProviderType;`. See the model inventory for field types.

<a id="32c6b350ee79cc56"></a>

## getProviders

DEX: `classes5.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingFeature;->getProviders()Landroidx/lifecycle/LiveData;
```


<a id="7980ab6edce889b8"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository$4;-><init>(Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProviderType;ZJJLjava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="a1299de1d91cfba5"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository$4;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `MESSAGING_VIDEO_MEETING`.
Model declarations: `Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository$4;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeeting;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/merged/gen/common/TimeRange$Builder;`. See the model inventory for field types.

<a id="5a5f0a815bc89c55"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/videomeeting/MessagingVideoMeetingUrl;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `https://teams.microsoft.com`.

<a id="0f01e4d247ab5640"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="95b9b35cddd2f098"></a>

## getDataBinder

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/messaging/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="86903fd7d73979a6"></a>

## internalGetViewDataBinding0$9

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/messaging/view/DataBinderMapperImpl;->internalGetViewDataBinding0$9(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="3d039fdfa7ab03e0"></a>

## internalGetViewDataBinding1$9

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/messaging/view/DataBinderMapperImpl;->internalGetViewDataBinding1$9(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="b0981ed6d5cc5199"></a>

## internalGetViewDataBinding2$3

DEX: `classes5.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/messaging/view/DataBinderMapperImpl;->internalGetViewDataBinding2$3(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="3c6af03edda96eda"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messaging/voice/VoiceRecorderPresenter$2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/120710`.
