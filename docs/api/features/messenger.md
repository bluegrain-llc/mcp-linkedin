# messenger: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [collect](#5fa22b397631d0ca) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [<clinit>](#a6c1093fd0fbb92b) |  | voyagerContentcreationDashUpdateUrlPreview.8aee247b670f2afd97041b81d6cf25e7, voyagerFeedDashFeedbackForm.cdf00c36a5e34dc6deff9fd49257ea8c, voyagerFeedDashFeedbackForm.f584c7c0f8c7985a88b47ef2b2f4001e, voyagerIdentityDashProfiles.a9514b13fbbe46d365e1b7f8871360dc, voyagerMessagingDashAffiliatedMailboxes.3e0739e97595e825a9bbf8a20c28e597, voyagerMessagingDashAwayStatus.8bc9a0675586d62c5413ca1a3ddefbd8, voyagerMessagingDashAwayStatusV2.1f4481f6520fcf9ac74cd8451b486b7c, voyagerMessagingDashAwayStatusV2.b08e166509d0a8212cefecc3e737377b, voyagerMessagingDashAwayStatusV2.d7b9138505ab65bce09ad35a359b7abc, voyagerMessagingDashAwayStatusV2.ec3e6c48bf9d33ed8b6fd5cdbd679e87, voyagerMessagingDashCircleInvitations.199ae1dc3c28fff057405489f370eaf4, voyagerMessagingDashCircleInvitations.46ad5ebffb0893775eb31e237db4e608, voyagerMessagingDashCircleInvitations.8d62073f6cfba11a4579f1f514e2b3cd, voyagerMessagingDashCircleInvitations.ee1104ff4e8ab194bf06bf8cfe79bb59, voyagerMessagingDashComposeOptions.57cb6f0007f480d1f5f509b235b80e11, voyagerMessagingDashComposeViewContexts.538d5e1bb70b9d4911a21ff601613e9c, voyagerMessagingDashConversationNudges.b3752e082f368bf822393a6312a3153c, voyagerMessagingDashConversationVideoConferenceAccess.8d050de3aad68e64c87c4ff424b42c08, voyagerMessagingDashCredits.5b198f2bc2ac0933bc794c1dc3f85f0c, voyagerMessagingDashInteractiveMessagingComponents.69b036936eb223dacaba14cb29aa57e1, voyagerMessagingDashMessagePrefill.33ff2c8c2be6174aee199fb1304d8787, voyagerMessagingDashMessagingSettings.77c1d17e342fb83d63647c38c1764ffa, voyagerMessagingDashMessagingTypeahead.e95ebd5c1258a45317ec19b2f73cd32d, voyagerMessagingDashMessengerConversationDrafts.2dd655a0f9dd6f8391db559a364044bd, voyagerMessagingDashMessengerConversationDrafts.a6609bb32e0f828823fd4a8ab8940737, voyagerMessagingDashMessengerConversationDrafts.f02fce7d7c24efd0cbf6f21071977c69, voyagerMessagingDashMessengerConversations.0eab60c1f1f1e3a6d31aadd99819e2c3, voyagerMessagingDashMessengerConversations.676f7f56a71a6d38fac941d85d9fe7b1, voyagerMessagingDashMessengerConversations.7dc50d3efc3953190125aca9c05f0af6, voyagerMessagingDashMessengerConversations.a9b5f88bcf8f56404a2893bac1803784, voyagerMessagingDashMessengerConversations.c22ba8e642f1c7c9a5d046cb241ec867, voyagerMessagingDashMessengerConversations.d285dc8b6bc1365864596522c7fae3d4, voyagerMessagingDashMessengerConversations.d316a7087e068c51d94c028372817e53, voyagerMessagingDashMessengerConversations.f224e88abd5175314ed0a2125e3295bb, voyagerMessagingDashMessengerConversations.fc784d0bfb32bddcd6d9198518d8e613, voyagerMessagingDashMessengerMailboxCounts.38774e372f7d9f6c941c78f2e0754b0a, voyagerMessagingDashMessengerMailboxRealtimeSubscriptionAuthorizationTokens.a068caa71b5933d6f9c0d886b0ad28b2, voyagerMessagingDashMessengerMessageDrafts.04ec315a163a27006f573ae2fcbe4f85, voyagerMessagingDashMessengerMessageDrafts.0b46f23fdb074dcc80714a59a4651b02, voyagerMessagingDashMessengerMessageDrafts.19a7376f568f945f988f941d99b3dfa0, voyagerMessagingDashMessengerMessageDrafts.25352497d17694760c4513c9db7ba146, voyagerMessagingDashMessengerMessageDrafts.2e6310d8c88fffa8c531c8b7c7706ec7, voyagerMessagingDashMessengerMessageDrafts.88b71ff786842587ca5b3babbe1cc110, voyagerMessagingDashMessengerMessageDrafts.c9dcb27ac92418d3b719aa63a66da325, voyagerMessagingDashMessengerMessageDrafts.ddc29f0f794e8b461cdb64a3f0417062, voyagerMessagingDashMessengerMessageDrafts.f596656958728a327ed12e4196e555c5, voyagerMessagingDashMessengerMessages.088633cd863c6f3e5f0055ede3f5bc39, voyagerMessagingDashMessengerMessages.24570c83ba4719dcebf3daa0f2fe7960, voyagerMessagingDashMessengerMessages.2e34c43cb6e2027955d616ce4abaf8ef, voyagerMessagingDashMessengerMessages.7cde5843a127bbecc3de900d3894a74a, voyagerMessagingDashMessengerMessages.abce2d46d96e7f44dd08ef104b6528c7, voyagerMessagingDashMessengerMessages.ce728cf30b424d4cfe58cd4149eb9780, voyagerMessagingDashMessengerMessages.dfa93a048d562df9b6f51d99f2edb330, voyagerMessagingDashMessengerMessagingParticipants.02ca5e9d6e1a9b5f74e9a50adaf7d0bc, voyagerMessagingDashMessengerMessagingParticipants.8cd34b3b0fa149cf1b74ae1bdea97567, voyagerMessagingDashMessengerQuickReplies.c8e2cd62c5c6d6ace49f85c8d7683bb8, voyagerMessagingDashMessengerRealtimeDecoration.1641dfaf6a2353e2b67fa10a6fd6d2e2, voyagerMessagingDashMessengerRealtimeDecoration.2b5f4190c3a5562a4b60ebc7ca1bec88, voyagerMessagingDashMessengerRealtimeDecoration.7088126b73204f1f5439bdbaabbb522e, voyagerMessagingDashMessengerRealtimeDecoration.81cb9144720f1c60a596f3f5da0965b8, voyagerMessagingDashMessengerRealtimeDecoration.bb285bf3b46b5cacee05780bfb1e7f70, voyagerMessagingDashMessengerRealtimeDecoration.d791db0fc81b1d8a05c41376a9e65809, voyagerMessagingDashMessengerRealtimeDecoration.d95ddc965354d4c6938d3f5312c0729e, voyagerMessagingDashMessengerRealtimeDecoration.ed8eed0f208197c6e4886db06fa92965, voyagerMessagingDashMessengerRealtimeDecoration.f269f2687d437a9126862d5b77efa10f, voyagerMessagingDashMessengerRealtimeDecoration.f6951621da80426a449fa0cfc41370e6, voyagerMessagingDashMessengerRealtimeDecoration.ffe64b2dadc7e40be383789ed76338ab, voyagerMessagingDashMessengerSeenReceipts.69009b69f5ac1e9866077f65a710a116, voyagerMessagingDashMessengerThirdPartyMedia.2fc46b82480c7af9e7e9fe2d41c00d0d, voyagerMessagingDashPremiumGeneratedMessageIntents.61dab94fd04a9072031bc9dff839d451, voyagerMessagingDashPremiumGeneratedMessages.299f5a588a96d9212327e09e0123ac9b, voyagerMessagingDashPremiumGeneratedMessages.4e8ec5f334257a1cfbd65589b6f4603d, voyagerMessagingDashPremiumGeneratedMessages.700f6b9808e088cf53dc013c31dde09c, voyagerMessagingDashPremiumGeneratedMessages.9bb87e085d4a55f28cc3a3659824404f, voyagerMessagingDashPremiumGeneratedMessages.ef736ff02e80c88c14d8113bc98c64a0, voyagerMessagingDashPresenceStatuses.34c0f44afe125266917222d1b89873b1, voyagerMessagingDashProfileVideos.74487e5dd07899fc3b461e96bd1713b0, voyagerMessagingDashRealtimeDecoration.5361adcbf48b93bf010d58932226b228, voyagerMessagingDashRecipientSuggestions.1ee585b4529e7475accda64ee90564bc, voyagerMessagingDashRecipientSuggestions.222b93ef5e11339b69e252b56d4e1b09, voyagerMessagingDashRecipientSuggestions.dc70b3c4806e2952e99709337c6dbd53, voyagerMessagingDashSecondaryInbox.94929c7049f97e84ae71cde84b1dd048, voyagerMessagingDashSponsoredMessagingBanner.dac5704ad0c866c6c43de8b315caff28, voyagerMessagingDashVirtualMeetingProvider.d7ed9cacc018c56e11ef4bc660e655be, voyagerNotificationsDashDirectConnectFeedback.b0702fa233b8f050cef900b41ed47d1e, voyagerOnboardingDashMemberHandles.56f662a193f5ae2f6883476539a403c1, voyagerPremiumDashFeatureAccess.844bdd039bbe8b5ef9220988b3363a98 |
| [<init>](#dd591fb60b3cc599) |  |  |
| [createMessagingAwayStatusV2](#72a65e13c34c00c4) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.AwayStatusForCreate | voyagerMessagingDashAwayStatusV2.ec3e6c48bf9d33ed8b6fd5cdbd679e87 |
| [messagingTypeaheadByKeywordAndTypes](#d58e7f7ac0163dfd) | arg0: java.lang.String, arg1: java.util.List | voyagerMessagingDashMessagingTypeahead.e95ebd5c1258a45317ec19b2f73cd32d |
| [premiumFeatureAccessByTypes](#cfb52c64a8700bcf) | arg0: java.util.List | voyagerPremiumDashFeatureAccess.844bdd039bbe8b5ef9220988b3363a98 |
| [recipientSuggestions](#33dff86c33180f75) | arg0: java.util.List | voyagerMessagingDashRecipientSuggestions.30d9390cd4877e4eaeb40980f922703d |
| [recipientSuggestionsWithoutVerificationData](#9b0b3e4073a85fda) | arg0: java.util.List | voyagerMessagingDashRecipientSuggestions.1ee585b4529e7475accda64ee90564bc |
| [updateMessagingAwayStatusV2](#45b52384a3c1270d) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.messaging.AwayStatusForUpdateWithId | voyagerMessagingDashAwayStatusV2.d7b9138505ab65bce09ad35a359b7abc |
| [isDraftsAndFailedMessagesPurged](#ace2bcacce72584d) | arg0: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [<clinit>](#76dd191a35df0030) |  |  |
| [invokeSuspend](#e06477005cfa1373) | arg0: java.lang.Object | voyagerMessagingDashMessengerConversations.7dc50d3efc3953190125aca9c05f0af6 |
| [invokeSuspend](#e1f0501b1d78bbb0) | arg0: java.lang.Object | voyagerMessagingDashMessengerConversations.0eab60c1f1f1e3a6d31aadd99819e2c3 |
| [invokeSuspend](#154c3a7b21a0499c) | arg0: java.lang.Object |  |
| [sendTypingIndicator](#f22968f12195bab5) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [updateNotificationStatus](#b5cda109d60d5224) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.messenger.NotificationStatus, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [invokeSuspend](#4b66c3f9d9b3b51c) | arg0: java.lang.Object | voyagerMessagingDashMessengerMessages.2e34c43cb6e2027955d616ce4abaf8ef |
| [invokeSuspend](#1e479bc4427602e1) | arg0: java.lang.Object | voyagerMessagingDashMessengerMessages.7cde5843a127bbecc3de900d3894a74a |
| [getQuickReplies](#81709c0b6d002ce5) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerMessagingDashMessengerQuickReplies.c8e2cd62c5c6d6ace49f85c8d7683bb8 |
| [getReactors](#a0a60a212d5fd776) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerMessagingDashMessengerMessagingParticipants.02ca5e9d6e1a9b5f74e9a50adaf7d0bc |
| [getSeenReceipts](#292a262ff6d8449b) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl | voyagerMessagingDashMessengerSeenReceipts.69009b69f5ac1e9866077f65a710a116 |
| [invokeSuspend](#e7d0767a7cf4c1ee) | arg0: java.lang.Object |  |
| [invokeSuspend](#c4ab0f6221d23135) | arg0: java.lang.Object |  |
| [invokeSuspend](#5940b6fe3e065547) | arg0: java.lang.Object | voyagerMessagingDashMessengerMessages.088633cd863c6f3e5f0055ede3f5bc39 |
| [invokeSuspend](#455fbfb348d75d24) | arg0: java.lang.Object |  |
| [invokeSuspend](#6cc4dd1485740a69) | arg0: java.lang.Object |  |
| [newGraphQLRequestConfig$default](#9d68e5563b357668) | arg0: com.linkedin.android.messenger.data.networking.infra.MessengerCoroutineApiClientImpl, arg1: com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder, arg2: java.lang.String, arg3: androidx.collection.ArrayMap, arg4: int |  |
| [newPostRequestConfig$default](#d4ff08cdb5adf961) | arg0: com.linkedin.android.messenger.data.networking.infra.MessengerCoroutineApiClientImpl, arg1: java.lang.String, arg2: com.linkedin.data.lite.DataTemplateBuilder, arg3: com.linkedin.android.pegasus.gen.common.JsonModel, arg4: androidx.collection.ArrayMap, arg5: int |  |
| [submit](#d2a9ceedb4e0c46b) | arg0: com.linkedin.android.datamanager.RequestConfig, arg1: kotlin.coroutines.Continuation |  |
| [getBroadcastRealtimeTopic](#c3487b68874455b8) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String, arg2: com.linkedin.android.messenger.data.networking.realtime.model.RealtimeTopicConfig |  |
| [emitRealtimeTopicEvent](#595cfc346f8ac759) | arg0: com.linkedin.android.messenger.data.networking.realtime.model.RealtimeTopicConfig, arg1: com.linkedin.android.realtime.internal.RealTimeOnlineManager$4, arg2: kotlin.jvm.functions.Function1, arg3: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [emitRealtimeTopicListEvent](#c5606fe1ac0526e7) | arg0: com.linkedin.android.messenger.data.networking.realtime.model.RealtimeTopicConfig, arg1: com.linkedin.android.realtime.internal.RealTimeOnlineManager$4, arg2: com.linkedin.android.messenger.data.networking.realtime.MessengerRealtimeManagerImpl$$ExternalSyntheticLambda1, arg3: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [<init>](#41baa77913df12b1) | arg0: com.linkedin.android.realtime.api.RealTimeSystemManager, arg1: com.linkedin.android.messenger.data.networking.realtime.MessengerRealTimeHeartbeatConfigProvider, arg2: com.linkedin.android.realtime.internal.RealTimeFeatureManager, arg3: kotlin.coroutines.CoroutineContext |  |
| [buildUponRoot$default](#a5df7271601e8b1d) | arg0: com.linkedin.android.messenger.data.networking.uri.BaseRoute |  |
| [fireEvent](#bc8eea4f223318c3) | arg0: com.linkedin.android.architecture.data.Resource, arg1: com.linkedin.android.pegasus.gen.messenger.Message, arg2: long, arg3: com.linkedin.android.messenger.data.local.room.model.MessageToSend, arg4: java.lang.String, arg5: boolean, arg6: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [fireRecipientTrackingEvent](#a27d281feb3005ae) | arg0: com.linkedin.android.messenger.data.tracking.models.RecipientReliabilityEvent |  |

<a id="5fa22b397631d0ca"></a>

## collect

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/feature/MessageComposerImpl$special$$inlined$filter$1;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="a6c1093fd0fbb92b"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerContentcreationDashUpdateUrlPreview.8aee247b670f2afd97041b81d6cf25e7`, `voyagerFeedDashFeedbackForm.cdf00c36a5e34dc6deff9fd49257ea8c`, `voyagerFeedDashFeedbackForm.f584c7c0f8c7985a88b47ef2b2f4001e`, `voyagerIdentityDashProfiles.a9514b13fbbe46d365e1b7f8871360dc`, `voyagerMessagingDashAffiliatedMailboxes.3e0739e97595e825a9bbf8a20c28e597`, `voyagerMessagingDashAwayStatus.8bc9a0675586d62c5413ca1a3ddefbd8`, `voyagerMessagingDashAwayStatusV2.1f4481f6520fcf9ac74cd8451b486b7c`, `voyagerMessagingDashAwayStatusV2.b08e166509d0a8212cefecc3e737377b`, `voyagerMessagingDashAwayStatusV2.d7b9138505ab65bce09ad35a359b7abc`, `voyagerMessagingDashAwayStatusV2.ec3e6c48bf9d33ed8b6fd5cdbd679e87`, `voyagerMessagingDashCircleInvitations.199ae1dc3c28fff057405489f370eaf4`, `voyagerMessagingDashCircleInvitations.46ad5ebffb0893775eb31e237db4e608`, `voyagerMessagingDashCircleInvitations.8d62073f6cfba11a4579f1f514e2b3cd`, `voyagerMessagingDashCircleInvitations.ee1104ff4e8ab194bf06bf8cfe79bb59`, `voyagerMessagingDashComposeOptions.57cb6f0007f480d1f5f509b235b80e11`, `voyagerMessagingDashComposeViewContexts.538d5e1bb70b9d4911a21ff601613e9c`, `voyagerMessagingDashConversationNudges.b3752e082f368bf822393a6312a3153c`, `voyagerMessagingDashConversationVideoConferenceAccess.8d050de3aad68e64c87c4ff424b42c08`, `voyagerMessagingDashCredits.5b198f2bc2ac0933bc794c1dc3f85f0c`, `voyagerMessagingDashInteractiveMessagingComponents.69b036936eb223dacaba14cb29aa57e1`, `voyagerMessagingDashMessagePrefill.33ff2c8c2be6174aee199fb1304d8787`, `voyagerMessagingDashMessagingSettings.77c1d17e342fb83d63647c38c1764ffa`, `voyagerMessagingDashMessagingTypeahead.e95ebd5c1258a45317ec19b2f73cd32d`, `voyagerMessagingDashMessengerConversationDrafts.2dd655a0f9dd6f8391db559a364044bd`, `voyagerMessagingDashMessengerConversationDrafts.a6609bb32e0f828823fd4a8ab8940737`, `voyagerMessagingDashMessengerConversationDrafts.f02fce7d7c24efd0cbf6f21071977c69`, `voyagerMessagingDashMessengerConversations.0eab60c1f1f1e3a6d31aadd99819e2c3`, `voyagerMessagingDashMessengerConversations.676f7f56a71a6d38fac941d85d9fe7b1`, `voyagerMessagingDashMessengerConversations.7dc50d3efc3953190125aca9c05f0af6`, `voyagerMessagingDashMessengerConversations.a9b5f88bcf8f56404a2893bac1803784`, `voyagerMessagingDashMessengerConversations.c22ba8e642f1c7c9a5d046cb241ec867`, `voyagerMessagingDashMessengerConversations.d285dc8b6bc1365864596522c7fae3d4`, `voyagerMessagingDashMessengerConversations.d316a7087e068c51d94c028372817e53`, `voyagerMessagingDashMessengerConversations.f224e88abd5175314ed0a2125e3295bb`, `voyagerMessagingDashMessengerConversations.fc784d0bfb32bddcd6d9198518d8e613`, `voyagerMessagingDashMessengerMailboxCounts.38774e372f7d9f6c941c78f2e0754b0a`, `voyagerMessagingDashMessengerMailboxRealtimeSubscriptionAuthorizationTokens.a068caa71b5933d6f9c0d886b0ad28b2`, `voyagerMessagingDashMessengerMessageDrafts.04ec315a163a27006f573ae2fcbe4f85`, `voyagerMessagingDashMessengerMessageDrafts.0b46f23fdb074dcc80714a59a4651b02`, `voyagerMessagingDashMessengerMessageDrafts.19a7376f568f945f988f941d99b3dfa0`, `voyagerMessagingDashMessengerMessageDrafts.25352497d17694760c4513c9db7ba146`, `voyagerMessagingDashMessengerMessageDrafts.2e6310d8c88fffa8c531c8b7c7706ec7`, `voyagerMessagingDashMessengerMessageDrafts.88b71ff786842587ca5b3babbe1cc110`, `voyagerMessagingDashMessengerMessageDrafts.c9dcb27ac92418d3b719aa63a66da325`, `voyagerMessagingDashMessengerMessageDrafts.ddc29f0f794e8b461cdb64a3f0417062`, `voyagerMessagingDashMessengerMessageDrafts.f596656958728a327ed12e4196e555c5`, `voyagerMessagingDashMessengerMessages.088633cd863c6f3e5f0055ede3f5bc39`, `voyagerMessagingDashMessengerMessages.24570c83ba4719dcebf3daa0f2fe7960`, `voyagerMessagingDashMessengerMessages.2e34c43cb6e2027955d616ce4abaf8ef`, `voyagerMessagingDashMessengerMessages.7cde5843a127bbecc3de900d3894a74a`, `voyagerMessagingDashMessengerMessages.abce2d46d96e7f44dd08ef104b6528c7`, `voyagerMessagingDashMessengerMessages.ce728cf30b424d4cfe58cd4149eb9780`, `voyagerMessagingDashMessengerMessages.dfa93a048d562df9b6f51d99f2edb330`, `voyagerMessagingDashMessengerMessagingParticipants.02ca5e9d6e1a9b5f74e9a50adaf7d0bc`, `voyagerMessagingDashMessengerMessagingParticipants.8cd34b3b0fa149cf1b74ae1bdea97567`, `voyagerMessagingDashMessengerQuickReplies.c8e2cd62c5c6d6ace49f85c8d7683bb8`, `voyagerMessagingDashMessengerRealtimeDecoration.1641dfaf6a2353e2b67fa10a6fd6d2e2`, `voyagerMessagingDashMessengerRealtimeDecoration.2b5f4190c3a5562a4b60ebc7ca1bec88`, `voyagerMessagingDashMessengerRealtimeDecoration.7088126b73204f1f5439bdbaabbb522e`, `voyagerMessagingDashMessengerRealtimeDecoration.81cb9144720f1c60a596f3f5da0965b8`, `voyagerMessagingDashMessengerRealtimeDecoration.bb285bf3b46b5cacee05780bfb1e7f70`, `voyagerMessagingDashMessengerRealtimeDecoration.d791db0fc81b1d8a05c41376a9e65809`, `voyagerMessagingDashMessengerRealtimeDecoration.d95ddc965354d4c6938d3f5312c0729e`, `voyagerMessagingDashMessengerRealtimeDecoration.ed8eed0f208197c6e4886db06fa92965`, `voyagerMessagingDashMessengerRealtimeDecoration.f269f2687d437a9126862d5b77efa10f`, `voyagerMessagingDashMessengerRealtimeDecoration.f6951621da80426a449fa0cfc41370e6`, `voyagerMessagingDashMessengerRealtimeDecoration.ffe64b2dadc7e40be383789ed76338ab`, `voyagerMessagingDashMessengerSeenReceipts.69009b69f5ac1e9866077f65a710a116`, `voyagerMessagingDashMessengerThirdPartyMedia.2fc46b82480c7af9e7e9fe2d41c00d0d`, `voyagerMessagingDashPremiumGeneratedMessageIntents.61dab94fd04a9072031bc9dff839d451`, `voyagerMessagingDashPremiumGeneratedMessages.299f5a588a96d9212327e09e0123ac9b`, `voyagerMessagingDashPremiumGeneratedMessages.4e8ec5f334257a1cfbd65589b6f4603d`, `voyagerMessagingDashPremiumGeneratedMessages.700f6b9808e088cf53dc013c31dde09c`, `voyagerMessagingDashPremiumGeneratedMessages.9bb87e085d4a55f28cc3a3659824404f`, `voyagerMessagingDashPremiumGeneratedMessages.ef736ff02e80c88c14d8113bc98c64a0`, `voyagerMessagingDashPresenceStatuses.34c0f44afe125266917222d1b89873b1`, `voyagerMessagingDashProfileVideos.74487e5dd07899fc3b461e96bd1713b0`, `voyagerMessagingDashRealtimeDecoration.5361adcbf48b93bf010d58932226b228`, `voyagerMessagingDashRecipientSuggestions.1ee585b4529e7475accda64ee90564bc`, `voyagerMessagingDashRecipientSuggestions.222b93ef5e11339b69e252b56d4e1b09`, `voyagerMessagingDashRecipientSuggestions.dc70b3c4806e2952e99709337c6dbd53`, `voyagerMessagingDashSecondaryInbox.94929c7049f97e84ae71cde84b1dd048`, `voyagerMessagingDashSponsoredMessagingBanner.dac5704ad0c866c6c43de8b315caff28`, `voyagerMessagingDashVirtualMeetingProvider.d7ed9cacc018c56e11ef4bc660e655be`, `voyagerNotificationsDashDirectConnectFeedback.b0702fa233b8f050cef900b41ed47d1e`, `voyagerOnboardingDashMemberHandles.56f662a193f5ae2f6883476539a403c1`, `voyagerPremiumDashFeatureAccess.844bdd039bbe8b5ef9220988b3363a98`.

<a id="dd591fb60b3cc599"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;-><init>()V
```


<a id="72a65e13c34c00c4"></a>

## createMessagingAwayStatusV2

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;->createMessagingAwayStatusV2(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AwayStatusForCreate;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `input` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMessagingDashAwayStatusV2.ec3e6c48bf9d33ed8b6fd5cdbd679e87`.
Response fields: `createMessagingDashAwayStatusV2`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="d58e7f7ac0163dfd"></a>

## messagingTypeaheadByKeywordAndTypes

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;->messagingTypeaheadByKeywordAndTypes(Ljava/lang/String;Ljava/util/List;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `types` | `parameter:arg1` | Unknown |
| `keyword` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMessagingDashMessagingTypeahead.e95ebd5c1258a45317ec19b2f73cd32d`.
Response fields: `messagingDashMessagingTypeaheadByTypeaheadKeyword`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingTypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="cfb52c64a8700bcf"></a>

## premiumFeatureAccessByTypes

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;->premiumFeatureAccessByTypes(Ljava/util/List;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `featureAccessTypes` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerPremiumDashFeatureAccess.844bdd039bbe8b5ef9220988b3363a98`.
Response fields: `premiumDashFeatureAccessByFeatureAccessTypes`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccess;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="33dff86c33180f75"></a>

## recipientSuggestions

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;->recipientSuggestions(Ljava/util/List;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `selectedRecipientUrns` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMessagingDashRecipientSuggestions.30d9390cd4877e4eaeb40980f922703d`.
Response fields: `messagingDashRecipientSuggestionsBySelectedRecipients`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/SuggestedRecipientList;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="9b0b3e4073a85fda"></a>

## recipientSuggestionsWithoutVerificationData

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;->recipientSuggestionsWithoutVerificationData(Ljava/util/List;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `selectedRecipientUrns` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMessagingDashRecipientSuggestions.1ee585b4529e7475accda64ee90564bc`.
Response fields: `messagingDashRecipientSuggestionsBySelectedRecipients`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/SuggestedRecipientList;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="45b52384a3c1270d"></a>

## updateMessagingAwayStatusV2

DEX: `classes5.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;->updateMessagingAwayStatusV2(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/AwayStatusForUpdateWithId;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerMessagingDashAwayStatusV2.d7b9138505ab65bce09ad35a359b7abc`.
Response fields: `updateMessagingDashAwayStatusV2`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="ace2bcacce72584d"></a>

## isDraftsAndFailedMessagesPurged

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/local/dao/LocalPreferencesImpl;->isDraftsAndFailedMessagesPurged(Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="76dd191a35df0030"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/messenger/data/local/room/json/TemplateSerializationUtils;-><clinit>()V
```


<a id="e06477005cfa1373"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/ConversationReadNetworkStoreImpl$getConversationsByCategory$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `category` | `field:Lcom/linkedin/android/messenger/data/networking/impl/ConversationReadNetworkStoreImpl$getConversationsByCategory$2;->$category Ljava/lang/String;` | Unknown |
| `mailboxUrn` | `toString(field:Lcom/linkedin/android/messenger/data/networking/impl/ConversationReadNetworkStoreImpl$getConversationsByCategory$2;->$mailboxUrn Lcom/linkedin/android/pegasus/gen/common/Urn;)` | Unknown |
| `count` | `register:v8` | Unknown |
| `lastUpdatedBefore` | `register:v8` | Unknown |
| `nextCursor` | `register:v8` | Unknown |

Persisted queries: `voyagerMessagingDashMessengerConversations.7dc50d3efc3953190125aca9c05f0af6`.
Model declarations: `Lcom/linkedin/android/messenger/data/networking/impl/ConversationReadNetworkStoreImpl$getConversationsByCategory$2;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation;`, `Lcom/linkedin/android/pegasus/gen/messenger/ConversationCursorMetadata;`. See the model inventory for field types.

<a id="e1f0501b1d78bbb0"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/ConversationReadNetworkStoreImpl$getConversationsBySearchCriteria$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `mailboxUrn` | `register:v8` | Unknown |
| `categories` | `register:v8` | Unknown |
| `count` | `field:Lcom/linkedin/android/messenger/data/networking/impl/ConversationReadNetworkStoreImpl$getConversationsBySearchCriteria$2;->$count Ljava/lang/Integer;` | Unknown |
| `firstDegreeConnections` | `register:v8` | Unknown |
| `keywords` | `register:v8` | Unknown |
| `nextCursor` | `register:v8` | Unknown |
| `read` | `register:v11` | Unknown |
| `authorUrns` | `register:v10` | Unknown |
| `hasLastMessage` | `register:v10` | Unknown |

Persisted queries: `voyagerMessagingDashMessengerConversations.0eab60c1f1f1e3a6d31aadd99819e2c3`.
Model declarations: `Lcom/linkedin/android/messenger/data/networking/impl/ConversationReadNetworkStoreImpl$getConversationsBySearchCriteria$2;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation;`, `Lcom/linkedin/android/pegasus/gen/messenger/ConversationCursorMetadata;`. See the model inventory for field types.

<a id="154c3a7b21a0499c"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/ConversationWriteNetworkStoreImpl$addCategory$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="f22968f12195bab5"></a>

## sendTypingIndicator

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/ConversationWriteNetworkStoreImpl;->sendTypingIndicator(Lcom/linkedin/android/pegasus/gen/common/Urn;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="b5cda109d60d5224"></a>

## updateNotificationStatus

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/ConversationWriteNetworkStoreImpl;->updateNotificationStatus(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/messenger/NotificationStatus;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="4b66c3f9d9b3b51c"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageReadNetworkStoreImpl$getMessagesByAnchorTimestamp$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conversationUrn` | `toString(register:v9)` | Unknown |
| `deliveredAt` | `new:Ljava/lang/Long;` | Unknown |
| `countAfter` | `register:v3` | Unknown |
| `countBefore` | `register:v2` | Unknown |

Persisted queries: `voyagerMessagingDashMessengerMessages.2e34c43cb6e2027955d616ce4abaf8ef`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessageMetadata;`. See the model inventory for field types.

<a id="1e479bc4427602e1"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageReadNetworkStoreImpl$getMessagesByConversation$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conversationUrn` | `toString(register:v3)` | Unknown |
| `count` | `new:Ljava/lang/Integer;` | Unknown |
| `nextCursor` | `register:v7` | Unknown |
| `prevCursor` | `register:v1` | Unknown |

Persisted queries: `voyagerMessagingDashMessengerMessages.7cde5843a127bbecc3de900d3894a74a`.
Model declarations: `Lcom/linkedin/android/messenger/data/networking/impl/MessageReadNetworkStoreImpl$getMessagesByConversation$2;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessageMetadata;`. See the model inventory for field types.

<a id="81709c0b6d002ce5"></a>

## getQuickReplies

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageReadNetworkStoreImpl;->getQuickReplies(Lcom/linkedin/android/pegasus/gen/common/Urn;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conversationUrn` | `toString(register:v10)` | Unknown |

Persisted queries: `voyagerMessagingDashMessengerQuickReplies.c8e2cd62c5c6d6ace49f85c8d7683bb8`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/QuickReply;`. See the model inventory for field types.

<a id="a0a60a212d5fd776"></a>

## getReactors

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageReadNetworkStoreImpl;->getReactors(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `messageUrn` | `toString(register:v9)` | Unknown |
| `emoji` | `register:v10` | Unknown |

Persisted queries: `voyagerMessagingDashMessengerMessagingParticipants.02ca5e9d6e1a9b5f74e9a50adaf7d0bc`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessagingParticipant;`. See the model inventory for field types.

<a id="292a262ff6d8449b"></a>

## getSeenReceipts

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageReadNetworkStoreImpl;->getSeenReceipts(Lcom/linkedin/android/pegasus/gen/common/Urn;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `conversationUrn` | `toString(register:v10)` | Unknown |

Persisted queries: `voyagerMessagingDashMessengerSeenReceipts.69009b69f5ac1e9866077f65a710a116`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/messenger/SeenReceipt;`. See the model inventory for field types.

<a id="e7d0767a7cf4c1ee"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageWriteNetworkStoreImpl$createMessage$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/messenger/data/networking/impl/MessageWriteNetworkStoreImpl$createMessage$2;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message;`. See the model inventory for field types.

<a id="c4ab0f6221d23135"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageWriteNetworkStoreImpl$react$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/messenger/data/networking/impl/MessageWriteNetworkStoreImpl$react$2;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="5940b6fe3e065547"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageWriteNetworkStoreImpl$recallMessage$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Persisted queries: `voyagerMessagingDashMessengerMessages.088633cd863c6f3e5f0055ede3f5bc39`.
Response fields: `doRecallMessengerMessages`.
Model declarations: `Lcom/linkedin/android/messenger/data/networking/impl/MessageWriteNetworkStoreImpl$recallMessage$2;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="455fbfb348d75d24"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/impl/MessageWriteNetworkStoreImpl$sendDeliveryAcknowledgement$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/messenger/data/networking/impl/MessageWriteNetworkStoreImpl$sendDeliveryAcknowledgement$2;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="6cc4dd1485740a69"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/infra/MessengerCoroutineApiClientImpl$submit$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="9d68e5563b357668"></a>

## newGraphQLRequestConfig$default

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.GraphQLRequestConfig`.

```text
Lcom/linkedin/android/messenger/data/networking/infra/MessengerCoroutineApiClientImpl;->newGraphQLRequestConfig$default(Lcom/linkedin/android/messenger/data/networking/infra/MessengerCoroutineApiClientImpl;Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;Ljava/lang/String;Landroidx/collection/ArrayMap;I)Lcom/linkedin/android/datamanager/GraphQLRequestConfig;
```


<a id="d4ff08cdb5adf961"></a>

## newPostRequestConfig$default

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.PutRequestConfig`.

```text
Lcom/linkedin/android/messenger/data/networking/infra/MessengerCoroutineApiClientImpl;->newPostRequestConfig$default(Lcom/linkedin/android/messenger/data/networking/infra/MessengerCoroutineApiClientImpl;Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Landroidx/collection/ArrayMap;I)Lcom/linkedin/android/datamanager/PutRequestConfig;
```


<a id="d2a9ceedb4e0c46b"></a>

## submit

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/infra/MessengerCoroutineApiClientImpl;->submit(Lcom/linkedin/android/datamanager/RequestConfig;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="c3487b68874455b8"></a>

## getBroadcastRealtimeTopic

DEX: `classes5.dex`. Return: `com.linkedin.android.realtime.api.model.RealTimeTopic`.

```text
Lcom/linkedin/android/messenger/data/networking/realtime/MessengerRealtimeManagerImpl$Companion;->getBroadcastRealtimeTopic(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/messenger/data/networking/realtime/model/RealtimeTopicConfig;)Lcom/linkedin/android/realtime/api/model/RealTimeTopic;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/GraphQLQueryParams$Builder;`. See the model inventory for field types.

<a id="595cfc346f8ac759"></a>

## emitRealtimeTopicEvent

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/realtime/MessengerRealtimeManagerImpl;->emitRealtimeTopicEvent(Lcom/linkedin/android/messenger/data/networking/realtime/model/RealtimeTopicConfig;Lcom/linkedin/android/realtime/internal/RealTimeOnlineManager$4;Lkotlin/jvm/functions/Function1;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`, `Lcom/linkedin/android/realtime/realtimefrontend/CustomDecoratedEvent;`. See the model inventory for field types.

<a id="c5606fe1ac0526e7"></a>

## emitRealtimeTopicListEvent

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/networking/realtime/MessengerRealtimeManagerImpl;->emitRealtimeTopicListEvent(Lcom/linkedin/android/messenger/data/networking/realtime/model/RealtimeTopicConfig;Lcom/linkedin/android/realtime/internal/RealTimeOnlineManager$4;Lcom/linkedin/android/messenger/data/networking/realtime/MessengerRealtimeManagerImpl$$ExternalSyntheticLambda1;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/ArrayGraphQLResultResponse;`, `Lcom/linkedin/android/realtime/realtimefrontend/CustomDecoratedEvent;`. See the model inventory for field types.

<a id="41baa77913df12b1"></a>

## <init>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messenger/data/networking/realtime/RealTimeSystemManagerDelegateImpl;-><init>(Lcom/linkedin/android/realtime/api/RealTimeSystemManager;Lcom/linkedin/android/messenger/data/networking/realtime/MessengerRealTimeHeartbeatConfigProvider;Lcom/linkedin/android/realtime/internal/RealTimeFeatureManager;Lkotlin/coroutines/CoroutineContext;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/ArrayGraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/realtime/api/RealTimeUrnFactory;`. See the model inventory for field types.

<a id="a5df7271601e8b1d"></a>

## buildUponRoot$default

DEX: `classes5.dex`. Return: `android.net.Uri$Builder`.

```text
Lcom/linkedin/android/messenger/data/networking/uri/BaseRoute;->buildUponRoot$default(Lcom/linkedin/android/messenger/data/networking/uri/BaseRoute;)Landroid/net/Uri$Builder;
```


<a id="bc8eea4f223318c3"></a>

## fireEvent

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/messenger/data/tracking/SendTrackingHandlerImpl;->fireEvent(Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/pegasus/gen/messenger/Message;JLcom/linkedin/android/messenger/data/local/room/model/MessageToSend;Ljava/lang/String;ZLkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/messenger/data/local/room/model/MessagesData;`, `Lcom/linkedin/android/messenger/data/local/room/model/MessagingSendMetadata;`, `Lcom/linkedin/android/messenger/data/tracking/models/SendReliabilityEvent$SendFail;`, `Lcom/linkedin/android/messenger/data/tracking/models/SendReliabilityEvent$SendSuccess;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation;`, `Lcom/linkedin/android/pegasus/gen/messenger/HostUrnData;`, `Lcom/linkedin/android/pegasus/gen/messenger/Message;`, `Lcom/linkedin/android/pegasus/gen/messenger/RenderContent;`, `Lcom/linkedin/android/pegasus/merged/gen/videocontent/VideoPlayMetadata;`. See the model inventory for field types.

<a id="a27d281feb3005ae"></a>

## fireRecipientTrackingEvent

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/messenger/data/tracking/TrackingManagerImpl;->fireRecipientTrackingEvent(Lcom/linkedin/android/messenger/data/tracking/models/RecipientReliabilityEvent;)V
```

Model declarations: `Lcom/linkedin/android/messenger/data/tracking/models/RecipientReliabilityEvent$ConversationsSyncConsumed;`, `Lcom/linkedin/android/messenger/data/tracking/models/RecipientReliabilityEvent$MessagesSyncConsumed;`, `Lcom/linkedin/android/messenger/data/tracking/models/RecipientReliabilityEvent$MessagingSyncClientFailure;`, `Lcom/linkedin/android/messenger/data/tracking/models/RecipientReliabilityEvent$RealtimeEventConsumed;`. See the model inventory for field types.
