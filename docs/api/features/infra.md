# infra: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onChanged](#4802d97fea999939) | arg0: java.lang.Object |  |
| [delete](#2f4ab0b78741f139) | arg0: com.linkedin.android.infra.CachedModelKey |  |
| [get](#b2d676c87f9e1816) | arg0: com.linkedin.android.infra.CachedModelKey, arg1: com.linkedin.data.lite.DataTemplateBuilder |  |
| [put](#7159ebaf1c4fa737) | arg0: com.linkedin.data.lite.RecordTemplate |  |
| [getCommenter](#4d81937fd47f423d) | arg0: com.linkedin.android.infra.network.I18NManager, arg1: com.linkedin.android.pegasus.gen.common.Urn |  |
| [getAppStoreLink](#a2f47b25bae93cc2) | arg0: java.lang.String, arg1: java.lang.String |  |
| [parseSuccessResponse](#199c0f4edf883f8b) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [onKeyUp](#dc90c53cbcf37c94) | arg0: int, arg1: android.view.KeyEvent |  |
| [onFragmentResumed](#608f06aeb939a49d) | arg0: androidx.fragment.app.FragmentManager, arg1: androidx.fragment.app.Fragment |  |
| [onClick](#0b4c8d6ecb024b7f) | arg0: android.content.DialogInterface, arg1: int |  |
| [navigateTo2FAChallenge](#28117c29e1ebd3af) | arg0: java.lang.String |  |
| [createAppShortcutInfo](#7f4eb9bcc56eb45f) | arg0: android.content.Context, arg1: com.linkedin.android.home.HomeIntent, arg2: com.linkedin.android.home.HomeBundle, arg3: com.linkedin.android.deeplink.routes.LinkingRoutes, arg4: java.lang.String, arg5: int, arg6: java.lang.String, arg7: android.content.Intent |  |
| [onAppProcessStarted](#5bebf07ac2df5d7e) | arg0: com.linkedin.android.app.FlagshipApplication |  |
| [run](#30aefe53e1d1ea6a) |  |  |
| [<clinit>](#9edbf485111aa0c2) |  |  |
| [getDataBinder](#01ed834dee463712) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [get](#75048e2d94a2bd58) |  |  |
| [get0](#bb0c514064515b1c) |  |  |
| [get1](#e0a76bd460515d38) |  |  |
| [get2](#d0903a5b933d3aec) |  |  |
| [get3](#2bcbce0241d878eb) |  |  |
| [get4](#4190c97befabdd4b) |  |  |
| [get6](#8d1ac31b1974d13f) |  |  |
| [get7](#ce15f9dc96477e17) |  |  |
| [get8](#cdaada80babc13c9) |  |  |
| [adsOptimizationServiceImpl](#b7e5c893d9fe45d6) |  |  |
| [appreciationModelUtils](#f701991e7b703223) |  |  |
| [careersGraphQLClient](#335d03be480056ec) |  |  |
| [coachChatRepository](#cdcd1212bdabdf84) |  |  |
| [commentActorTransformer](#b7b4928873ac7772) |  |  |
| [conversationsGraphQLClient](#8218b7bc3d889d59) |  |  |
| [conversionServiceImpl](#141abe2ebeedb92b) |  |  |
| [eventsGraphQLClient](#44af5cc71c9371e5) |  |  |
| [eventsRepositoryImpl](#41dc8539768aa4d5) |  |  |
| [feedAnnouncementComponentTransformer](#07498f2df3e357ff) |  |  |
| [feedDynamicPollCurrentQuestionTransformer](#5a81141bcb20dfc6) |  |  |
| [feedFrameworkGraphQLClient](#d79737095b9c511e) |  |  |
| [feedInterstitialComponentTransformer](#c3f45513eff3db98) |  |  |
| [feedPagesGraphQLClient](#45a62f5fcaa10145) |  |  |
| [groupsGraphQLClient](#67d9bd5c8c3efb26) |  |  |
| [groupsMembershipRepositoryImpl](#4c48c76dbd61e144) |  |  |
| [guideGraphQLClient](#0c31bb227121d7c3) |  |  |
| [invitationsRepository](#538e77e89162d496) |  |  |
| [jobAlertCreatorRepositoryImpl](#26350d48b368dba2) |  |  |
| [jobSeekerPreferencesRepositoryImpl](#306fe1eff3713d9c) |  |  |
| [marketplacesGraphQLClient](#a8641ba83c3f3d9b) |  |  |
| [mediaGraphQLClient](#6c528e53e26bc64f) |  |  |
| [messagingCreateVideoMeetingRepository](#f4f9e8ac44e4c342) |  |  |
| [messengerGraphQLClient](#b7019c42145d51b9) |  |  |
| [mynetworkGraphQLClient](#08db2a33154fca3b) |  |  |
| [notificationsGraphQLClient](#a34c7b85cf44ec1c) |  |  |
| [onboardingGraphQLClient](#417bd7e19bb2f4ed) |  |  |
| [openToJobsRepositoryImpl](#43abdf388f080323) |  |  |
| [pagesGraphQLClient](#7f7bd4b700786881) |  |  |
| [pollActionUtils](#ba86488c6064ba18) |  |  |
| [premiumGraphQLClient](#074c784b100f3505) |  |  |
| [profileGraphQLClient](#a4bb2fc7c333e6d3) |  |  |
| [profileRepositoryImpl](#44f97406f90e53c8) |  |  |
| [publishingGraphQLClient](#e8f64f45692f8a31) |  |  |
| [removeMentionActionHandler](#2e8fdb0e31a46b75) |  |  |
| [reportingServiceImpl](#e2f3311b28a441e4) |  |  |
| [revenueGraphQLClient](#bbf5e2a197b73c74) |  |  |
| [sduiAmbryUploaderImpl](#9284831720f6dae7) |  |  |
| [sduiOfflineActionExecutor](#a3bcce3f7401684d) |  |  |
| [sduiPrefetchHandler](#3e86f74a09cd0108) |  |  |
| [sduiRequestFactory](#df9c959136604ff2) |  |  |
| [searchGraphQLClient](#e026d48b9682f125) |  |  |
| [sharingGraphQLClient](#e5b74386860f2e66) |  |  |
| [treasuryItemRepositoryImpl](#fd58c4e1125083ff) |  |  |
| [updatesRepositoryConfigFactory](#94aa3422df05443d) |  |  |
| [get](#11a26f6bbf23794d) |  |  |
| [get9$1](#7811098be7bdccec) |  |  |
| [adsTestAppViewModelFactory](#f762708d0fc0fb4f) |  |  |
| [liveMuteManager](#1d959aa4818ef07a) |  |  |
| [mainFeedScreenCaptureUpdateProvider](#8a6559d24e7b0ecd) |  |  |
| [mapOfIntegerAndTabPrefetchHandler](#4324f7e546bb171a) |  |  |
| [sduiPrefetchHandler](#53f50dca8b35ef54) |  |  |
| [get](#6b8b9eff7ed569e8) |  |  |
| [get0$2](#1ca3ef7ae737678f) |  |  |
| [get14$1](#f54289563c7f47d0) |  |  |
| [get16$1](#b09f9387959520e2) |  |  |
| [get18](#e0cae3f701e8f9c2) |  |  |
| [get8$2](#976f9060fc46fdc1) |  |  |
| [detailedContributionPresenterCreatorImpl](#6294481dfdccb799) |  |  |
| [feedDevSettingListOfDevSetting](#d21f2a859ad449d8) |  |  |
| [setOfDevSetting](#43135398d3008275) |  |  |
| [updateMediaViewerViewPlugin](#8f77df3dc8a32016) |  |  |
| [setOfProvidedValueOfObjectBuilder](#166eb271b0bbf4fe) |  |  |
| [setOfProvidedValueOfObjectBuilder](#5d63844c83a63d2f) |  |  |
| [get](#819e0cb560edf41a) |  |  |
| [get0$5](#774907a64008582c) |  |  |
| [get1$5](#ece51fb81302a422) |  |  |
| [get3$3](#71d844763578c827) |  |  |
| [get4$3](#b8472492c64b56fa) |  |  |
| [adaptiveTabsFeature](#f2cc69bca3f23c86) |  |  |
| [coachSplashRepository](#5c13115e40fe33de) |  |  |
| [contentFirstProfileFeature](#2339189cf67d7390) |  |  |
| [contributionEditorFeatureImpl](#0185bd8d52e414a4) |  |  |
| [creatorDashboardFeature](#29efa0a1a7775eaa) |  |  |
| [feedDebugResponseFeature](#80b537cf83fc888c) |  |  |
| [formsFeatureImpl](#4f68da585d7de875) |  |  |
| [groupsEntityFeature](#ee9f6e2093e974a2) |  |  |
| [homeNavPanelFeature](#630caf2c80b30877) |  |  |
| [internalPreferencesRepository](#a79e3cf2aa21c60f) |  |  |
| [interventionFeature](#1a52640cb65b4b3d) |  |  |
| [jobAlertCardFeature](#152224030f2eb7fb) |  |  |
| [jobApplyFeature](#9fa6577a37f2486a) |  |  |
| [jobDetailConnectionsListFeature](#8fae7f095b4f3f22) |  |  |
| [jobDetailSectionFeature](#d150d8c4c87583c1) |  |  |
| [jobPreferencesFeature](#0decf29780648102) |  |  |
| [jobSearchHomeFeature](#9db9b7bac95024af) |  |  |
| [jobseekerFeature](#d4bcf93f24cff199) |  |  |
| [jserpRepository](#b00355e6e6ca060f) |  |  |
| [landingPagesRepository](#f9a772f20abe93d4) |  |  |
| [learningRepository](#8dc57d743d1698df) |  |  |
| [learningWatchpadVideoFeature](#e03977a95a5b3e95) |  |  |
| [libraFeatureImpl](#57a8309a4201804f) |  |  |
| [mainFeedUpdatesFeature](#d8f48fe698121ae1) |  |  |
| [nextBestActionsFeature](#c390b405a3788067) |  |  |
| [onboardingEducationFeature](#b61188920d956211) |  |  |
| [onboardingGeoLocationFeature](#40d276c4c2b89fdb) |  |  |
| [onboardingOpenToFeature](#f5d7e4b4de3f02ac) |  |  |
| [onboardingPositionEducationFeature](#3f2aca5bc9674b38) |  |  |
| [onboardingPositionFeature](#358f3e1398974056) |  |  |
| [openToInternalPreferencesDetailsFeature](#84663bbcce237980) |  |  |
| [organizationProductAddSkillManager](#ba76c44a106b20e2) |  |  |
| [pagesAdminFollowingTabFeature](#2f85e8fe05dc90d1) |  |  |
| [pagesAdminManageFollowingFeature](#1dc37613788b8105) |  |  |
| [pagesMemberEmployeeInviteFeature](#8ce88ca4272f33aa) |  |  |
| [payPreferencesFeature](#c268989836416fd8) |  |  |
| [postApplyEqualEmploymentOpportunityCommissionFeature](#c6d53a003608c09f) |  |  |
| [promoFeature](#a3ccf1d579cce53f) |  |  |
| [pymkFeature](#455c42e55533d412) |  |  |
| [semanticSearchLocationDistanceFeature](#f576c017380480a7) |  |  |
| [shakyAutoSuggestedEmployeeFeature](#9a6fe6ab619ad52c) |  |  |
| [skillAssessmentRepository](#a0e3bf26e5a84394) |  |  |
| [sponsoredInMailFeature](#842f62d4b3e8dccc) |  |  |
| [verificationEntryPointFeatureImpl](#b8bcda3db6300272) |  |  |
| [get](#ee727ee17b52ae90) |  |  |
| [get0$6](#b3eca5da817023fd) |  |  |
| [profileBuilderStepsFeature](#dd9a414eae871797) |  |  |
| [profileFeatureImpl](#17e68871ed97c9c9) |  |  |
| [profileImageViewerFeature](#91fd6b4ca4fa3c41) |  |  |
| [profileTopLevelFeature](#8cab465131d47887) |  |  |
| [resumeToProfileFeature](#d175699cff14700c) |  |  |
| [searchSharedFeature](#e0a27267d0337fc8) |  |  |
| [stepFeature](#a03f47d0116cc8a9) |  |  |
| [typeaheadSkillAssessmentSearchFeature](#be82b52f364612ec) |  |  |
| [callTreeGenerator](#d6769e3dc29d29f5) |  |  |
| [graphQLUtilImpl](#414dbec6a226ed67) |  |  |
| [infraGraphQLClient](#a5970fb518473f9e) |  |  |
| [qualtricsSurveyRepository](#f74d92320a288e6a) |  |  |
| [invoke](#27f6250ccd69d92b) | arg0: java.lang.Object |  |
| [invoke](#36e775b1639b5fba) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#eed1a4a0a91fd87b) | arg0: java.lang.Object |  |
| [trackServerInfoHeader](#3964912785b0c433) | arg0: java.util.Map |  |
| [<init>](#554bf68ecca9595b) | arg0: java.lang.String, arg1: int, arg2: java.lang.String |  |
| [generateCallTree](#b01890f04b6d7ef3) | arg0: android.content.Context, arg1: java.util.List | LAUNCH_ALERT |
| [onResponse](#e36d43c71703bf9c) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<init>](#1c181e6d4185b3bc) | arg0: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [delete](#0e748d17d02e0a8f) | arg0: java.lang.String |  |
| [read](#35069c4fd57a6751) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder, arg2: java.lang.String |  |
| [read](#257c2695beb19b48) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder, arg2: java.lang.String, arg3: boolean |  |
| [write](#3e0ba9c3a4a47880) | arg0: java.lang.String, arg1: com.linkedin.data.lite.RecordTemplate |  |
| [writeImmediately](#8a149e99354f62eb) | arg0: com.linkedin.data.lite.RecordTemplate |  |
| [onResponse](#29c6064dc342ea68) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [<init>](#2402607a4a3239d6) | arg0: com.linkedin.android.datamanager.interfaces.NetworkDataStore, arg1: com.linkedin.android.datamanager.interfaces.LocalDataStore, arg2: com.linkedin.consistency.ConsistencyManager, arg3: com.linkedin.android.datamanager.DataResponseParserFactory, arg4: com.linkedin.android.litrackinglib.metric.Tracker, arg5: com.linkedin.android.rumclient.RUMClient, arg6: com.linkedin.android.infra.network.InternetConnectionMonitor, arg7: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg8: com.linkedin.android.infra.data.GraphQLRequestLogger, arg9: com.linkedin.android.tracer.resourceload.NetworkResourceErrorClassifier, arg10: com.linkedin.android.tracer.resourceload.ResourceLoadTracer, arg11: com.linkedin.android.infra.lix.LixHelper, arg12: com.linkedin.android.tracking.sensor.MetricsSensor, arg13: com.linkedin.android.lixclient.LixManager |  |
| [getErrorModel](#3dbc0138cbefabf7) | arg0: com.linkedin.android.datamanager.DataManagerException, arg1: com.linkedin.data.lite.DataTemplateBuilder |  |
| [getErrorResponse](#a2ae5e10d5f797a6) | arg0: com.linkedin.android.datamanager.DataManagerException |  |
| [getUserVisibleException](#962d15d295d61b10) | arg0: com.linkedin.android.datamanager.DataManagerException |  |
| [reportMissingPageKey](#1f3f2c8d508d9cb0) | arg0: com.linkedin.android.datamanager.DataRequest |  |
| [submit](#0da63c61075e230a) | arg0: com.linkedin.android.datamanager.DataRequest$Builder |  |
| [submit](#e6eb891cf19a8a40) | arg0: com.linkedin.android.datamanager.DataRequest |  |
| [getAuthUrl](#10bdb378741de83a) |  |  |
| [getBaseUrl](#ad86bafa11374a61) |  |  |
| [<clinit>](#4188c8068a64f8ad) |  |  |
| [<clinit>](#7d5d60d9d17c73ee) |  |  |
| [<clinit>](#f25408d9a016b2fc) |  |  |
| [onSettingSelected](#ffb6e76233ef4539) | arg0: com.linkedin.android.dev.settings.DevSettingsListFragment |  |
| [overlayDevSettings](#affea156e83afad6) | arg0: com.linkedin.android.litrackinglib.metric.Tracker, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: com.linkedin.android.tracking.sensor.MetricsSensor, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: com.linkedin.android.lixclient.LixManager, arg5: android.content.Context, arg6: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg7: com.linkedin.android.lixclient.GuestLixManager, arg8: com.linkedin.android.lixclient.PagesLixManager, arg9: com.linkedin.android.infra.sdui.action.CollectionActionDebugController, arg10: com.linkedin.android.infra.sdui.utils.collections.CollectionActionsOverlayViewFactory |  |
| [provideDevSettings](#ffc6611c15a809b9) | arg0: com.linkedin.android.infra.shared.MemberUtil, arg1: com.linkedin.android.lixclient.GuestLixManager, arg2: com.linkedin.android.lixclient.LixManager, arg3: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg4: com.linkedin.android.infra.home.HomeSharedPreferences, arg5: com.linkedin.android.networking.cookies.LinkedInHttpCookieManager, arg6: com.linkedin.android.networking.NetworkClient, arg7: com.linkedin.android.networking.interfaces.NetworkEngine, arg8: com.linkedin.android.networking.interfaces.RequestFactory, arg9: com.linkedin.consistency.ConsistencyManager, arg10: com.linkedin.android.shaky.Shaky, arg11: com.linkedin.android.infra.app.AppBuildConfig, arg12: com.linkedin.android.infra.navigation.NavigationController |  |
| [onSettingSelected](#5877e3bd07cc6ad6) | arg0: com.linkedin.android.dev.settings.DevSettingsListFragment |  |
| [getGdprNoticeManager](#74e49af1d62ba0d7) |  |  |
| [shouldDisplayNotice](#cb9f0e43fe7c3513) | arg0: com.linkedin.gen.avro2pegasus.events.settings.NoticeType, arg1: com.linkedin.android.infra.gdpr.GdprNoticeUIManager$Callback |  |
| [invoke](#b7deb86360dc2df0) |  |  |
| [<init>](#aab9a9fa288aa4ae) | arg0: int |  |
| [<clinit>](#a4f8b7973ef7d64d) |  |  |
| [generateRequestBuilder](#8b428529048bca99) | arg0: com.linkedin.graphql.client.Query |  |
| [<clinit>](#660a64424a980dd0) |  | voyagerCoachDashDigest.4f9c661d0778e26aa032d27fc22b8986, voyagerCoachDashGaiRealtimeDecoration.68a20c7660a750d7988ecfd069df8b03, voyagerCoachDashHistory.618886f0c3360a1e04b5459071e959a5, voyagerCoachDashHistory.dc70f7766d12ce299dfc5185b1791ddd, voyagerCoachDashOnboarding.0ef95407feac5328254d1171d0e3bf0f, voyagerCoachDashPrompt.4e9bf9bb1fc991c31c273825a9f7e9a3, voyagerCoachDashPrompt.8d03da15e1912222ae7b7d399146d5f5, voyagerDashLaunchAlerts.94ed7129764ae5e969eb41f6cb512b83, voyagerDashMySettings.4cc7d776a7c308fabcdbaffb0057cb98, voyagerIdentityDashProfiles.7186fe864099dc0343c4b65e736363e9, voyagerIdentityDashProfiles.c373419325b0571f409fac35a93e7353, voyagerOnboardingDashDynamicAppIcon.3efaddda9a0c4bb80823cda4f24e9cae, voyagerSegmentsDashChameleonSegment.1de526acedae678b11009938016399df |
| [<init>](#b5f4a0343f9f6de2) |  |  |
| [coachChat](#330cd7c0061ccf5d) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.coach.CoachQueryContextV2ForInput | voyagerCoachDashPrompt.8d03da15e1912222ae7b7d399146d5f5 |
| [launchAlerts](#cae06851d3fef159) |  | voyagerDashLaunchAlerts.94ed7129764ae5e969eb41f6cb512b83 |
| [mySettings](#fbc037c6e180dfb9) |  | voyagerDashMySettings.4cc7d776a7c308fabcdbaffb0057cb98 |
| [invoke](#e4643b92119a80f7) |  | GRAPHQL |
| [addFeedbackAttachment](#fa6d05e6ef640282) | arg0: android.net.Uri, arg1: coil3.disk.DiskLruCache$Editor |  |
| [submitFeedback](#cdae47bceee8b035) | arg0: java.util.AbstractList, arg1: java.util.List, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String, arg6: com.linkedin.android.infra.mediaupload.MediaUploader$ShakyFeedbackListener, arg7: java.util.ArrayList |  |
| [tryExtract](#6b3e4cea3ab832c5) | arg0: java.lang.Throwable |  |
| [attachToGraphQLRequestBuilder](#bb2762090a4693ed) | arg0: com.linkedin.android.datamanager.DataRequest$Builder, arg1: com.linkedin.android.pem.PemTracker, arg2: java.util.Set, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [attachToRequestBuilder](#f67f71571e0a84a2) | arg0: com.linkedin.android.datamanager.DataRequest$Builder, arg1: com.linkedin.android.pem.PemTracker, arg2: java.util.Set, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.util.List |  |
| [deeplinkHelper](#01b3be973db9d0c4) | arg0: android.content.Context, arg1: com.linkedin.android.growth.onboarding.OnboardingIntent, arg2: com.linkedin.android.home.HomeIntent, arg3: com.linkedin.android.l2m.deeplink.ContactsProxyIntent, arg4: com.linkedin.android.mynetwork.ConnectedIntent, arg5: com.linkedin.android.mynetwork.invitations.InvitationsIntent, arg6: com.linkedin.android.mynetwork.heathrow.InviteAcceptIntent, arg7: com.linkedin.android.mynetwork.heathrow.connectflow.AcceptedInvitationIntent, arg8: com.linkedin.android.mynetwork.heathrow.SendInviteIntent, arg9: com.linkedin.android.mynetwork.heathrow.InviteIgnoreIntent, arg10: com.linkedin.android.premium.uam.shared.WvmpIntentBuilder, arg11: com.linkedin.android.messaging.messagelist.MessageListLeverIntent, arg12: com.linkedin.android.messaging.compose.ComposeLeverIntent, arg13: com.linkedin.android.premium.uam.chooser.ChooserIntent, arg14: com.linkedin.android.mynetwork.home.PymkIntent, arg15: com.linkedin.android.infra.navigation.DeeplinkNavigationIntent, arg16: com.linkedin.android.litrackinglib.metric.Tracker, arg17: com.linkedin.android.infra.lix.LixHelper |  |
| [presenceSettingsManager](#7c76e0cbf7a5a20c) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.networking.interfaces.RequestFactory, arg2: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg3: android.content.Context |  |
| [realtimeGraphQLHeaderProvider](#9e865d5bf929d1e6) |  |  |
| [semaphoreNetworkManager](#7c73ca3fa688961b) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.networking.interfaces.RequestFactory, arg2: com.linkedin.android.datamanager.DataRequestBodyFactory, arg3: com.linkedin.android.datamanager.DataResponseParserFactory, arg4: com.linkedin.android.infra.data.FlagshipSharedPreferences |  |
| [addCookiesToCookieManager](#33c6f9041bd4b79b) | arg0: android.webkit.CookieManager |  |
| [getCookie](#4b5501186bc63df1) | arg0: java.lang.String, arg1: java.lang.String |  |
| [performGET](#d34d0380f8c2633c) | arg0: java.lang.String, arg1: java.util.Map, arg2: com.linkedin.android.liauthlib.network.HttpOperationListener |  |
| [performGET](#509eab9da3c2ae73) | arg0: java.lang.String, arg1: java.util.Map, arg2: com.linkedin.android.liauthlib.network.HttpOperationListener, arg3: com.linkedin.android.liauthlib.network.PemRawResponseListener |  |
| [performPOST](#7e5f3a81a9c09db2) | arg0: java.lang.String, arg1: java.util.Map, arg2: int, arg3: byte[], arg4: com.linkedin.android.liauthlib.network.HttpOperationListener |  |
| [performPOST](#e080461d9f791ee4) | arg0: java.lang.String, arg1: java.util.Map, arg2: int, arg3: byte[], arg4: com.linkedin.android.liauthlib.network.HttpOperationListener, arg5: com.linkedin.android.liauthlib.network.PemRawResponseListener |  |
| [authHttpStack](#8205edaa0631f750) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.networking.interfaces.RequestFactory, arg2: android.content.Context, arg3: com.linkedin.android.infra.network.IntegrityTokenHolder, arg4: dagger.Lazy |  |
| [provideDataRequestBodyFactory](#8c08cb10b34bcc4a) | arg0: com.linkedin.android.datamanager.DataManagerSymbolTableProvider |  |
| [provideDataResponseParserFactory](#e067f6e98d39d1d9) | arg0: com.linkedin.android.datamanager.DataManagerSymbolTableProvider |  |
| [provideNetworkDataStore](#1022c1aea8e9cc09) | arg0: android.content.Context, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.datamanager.DataRequestBodyFactory, arg4: com.linkedin.android.datamanager.DataResponseParserFactory, arg5: com.linkedin.android.infra.lix.LixHelper, arg6: com.linkedin.android.infra.data.FlagshipSharedPreferences |  |
| [provideSymbolTableProvider](#1a1d10aad62b16ef) |  |  |
| [provideInfraGraphQLClient](#970be8d05bf0da09) | arg0: com.linkedin.android.infra.graphql.GraphQLUtil |  |
| [authenticatedLixManager](#76572a63bd97dac3) | arg0: android.content.Context, arg1: java.util.concurrent.ScheduledExecutorService, arg2: com.linkedin.android.networking.NetworkClient, arg3: com.linkedin.android.networking.interfaces.RequestFactory, arg4: com.linkedin.android.lixclient.PersistentLixStorage, arg5: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg6: com.linkedin.android.litrackinglib.metric.Tracker, arg7: java.util.Set, arg8: com.linkedin.android.infra.lix.LixStore, arg9: com.linkedin.android.infra.CrashLoopRegistry |  |
| [guestLixManager](#e68e5117532d2af8) | arg0: android.content.Context, arg1: java.util.concurrent.ScheduledExecutorService, arg2: com.linkedin.android.networking.NetworkClient, arg3: com.linkedin.android.networking.interfaces.RequestFactory, arg4: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg5: com.linkedin.android.litrackinglib.metric.Tracker, arg6: java.util.Set, arg7: com.linkedin.android.infra.lix.LixStore, arg8: com.linkedin.android.lixclient.PersistentLixStorage, arg9: com.linkedin.android.lixclient.PersistentLixStorage |  |
| [pagesLixManager](#fe88f4236acce4aa) | arg0: android.content.Context, arg1: java.util.concurrent.ScheduledExecutorService, arg2: com.linkedin.android.networking.NetworkClient, arg3: com.linkedin.android.networking.interfaces.RequestFactory, arg4: com.linkedin.android.litrackinglib.metric.Tracker |  |
| [imageloaderNetworkClient](#b0a7631b106ff219) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.NetworkEngine, arg2: com.linkedin.android.networking.AppConfig, arg3: com.linkedin.android.networking.interfaces.InternationalizationApi, arg4: com.linkedin.android.networking.postloginchallenge.PostLoginChallengeListener, arg5: java.util.concurrent.ExecutorService |  |
| [networkClient](#882eec0f7657f346) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.NetworkEngine, arg2: com.linkedin.android.networking.AppConfig, arg3: com.linkedin.android.networking.interfaces.InternationalizationApi, arg4: com.linkedin.android.networking.debug.disruption.DisruptionHandler, arg5: com.linkedin.android.networking.postloginchallenge.PostLoginChallengeListener, arg6: java.util.concurrent.ExecutorService, arg7: com.linkedin.android.lixclient.PersistentLixStorage |  |
| [networkEngine](#2fafd10d4243ac87) | arg0: android.content.Context, arg1: com.linkedin.android.networking.cookies.LinkedInHttpCookieManager, arg2: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg3: com.linkedin.android.infra.network.AppNetworkingConfig, arg4: com.linkedin.android.lixclient.PersistentLixStorage |  |
| [nonLinkedInNetworkClient](#b080f5dcf294e9ec) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.NetworkEngine, arg2: java.util.concurrent.ExecutorService |  |
| [trackingNetworkClient](#dbd7c73dfebba9d4) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.NetworkEngine, arg2: com.linkedin.android.networking.AppConfig, arg3: com.linkedin.android.networking.interfaces.InternationalizationApi, arg4: com.linkedin.android.networking.postloginchallenge.PostLoginChallengeListener, arg5: java.util.concurrent.ExecutorService |  |
| [connectionMonitor](#460f4fea7978088b) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.NetworkEngine |  |
| [longPollNetworkClient](#669e936aa4cfa802) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.NetworkEngine, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.networking.AppConfig, arg4: com.linkedin.android.networking.interfaces.InternationalizationApi |  |
| [provideTrackingTransportConfig](#c105c36391623d7e) | arg0: com.linkedin.android.infra.network.AppNetworkingConfig |  |
| [provideMetricsSensor](#cde6fc19e723c065) | arg0: com.linkedin.android.infra.app.BaseApplication, arg1: com.linkedin.android.infra.network.AppNetworkingConfig, arg2: com.linkedin.android.tracking.v2.network.LiTrackingNetworkStack, arg3: com.linkedin.android.lixclient.PersistentLixStorage, arg4: dagger.Lazy |  |
| [metricSensorNetworkStack](#a0ac839e7a0349aa) | arg0: android.content.Context, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory |  |
| [trackingNetworkStack](#0cf5fc8987ff65bc) | arg0: android.content.Context, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.infra.tracking.TrackingNetworkResponseManager |  |
| [onCreate](#2c0cf759d7a3cab1) | arg0: android.os.Bundle |  |
| [startEarlyScreenRequest](#4338c3fcca3e149b) | arg0: int, arg1: android.os.Bundle |  |
| [openPasswordResetUrl](#40ee8edf7a98f9b8) | arg0: android.app.Activity, arg1: java.lang.String, arg2: com.linkedin.android.liauthlib.common.LiAuthResponse$AuthListener |  |
| [<init>](#8cdc0eee840b3e4b) | arg0: int, arg1: java.lang.String, arg2: com.linkedin.android.networking.interfaces.ResponseListener, arg3: com.linkedin.android.networking.interfaces.RequestDelegate, arg4: boolean, arg5: long, arg6: long | LAUNCH_ALERT |
| [handleStatusCode](#cafdf529287a6d02) | arg0: int, arg1: com.linkedin.android.networking.request.AbstractRequest, arg2: com.linkedin.android.networking.interfaces.RawResponse, arg3: byte[] |  |
| [handleStatusCode](#c1c6dcce49feae7f) | arg0: int, arg1: com.linkedin.android.networking.request.AbstractRequest, arg2: com.linkedin.android.networking.interfaces.RawResponse, arg3: byte[] |  |
| [intercept](#a52d567a73f89ca7) | arg0: androidx.media3.common.util.GlProgram |  |
| [intercept](#3dd8a3163ab2f986) | arg0: androidx.media3.common.util.GlProgram |  |
| [configure](#adf18f751a27fd0d) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.infra.network.UnauthorizedStatusCodeHandler, arg2: com.linkedin.android.infra.network.ForbiddenStatusCodeHandler, arg3: com.linkedin.android.infra.networking.VoyagerNetworkRequestLogger |  |
| [getAbsoluteRequest](#f3c0397c403771a9) | arg0: int, arg1: java.lang.String, arg2: com.linkedin.android.networking.interfaces.ResponseListener, arg3: android.content.Context, arg4: com.linkedin.android.networking.interfaces.RequestDelegate |  |
| [getRelativeRequest](#31db1d5aff1349f4) | arg0: int, arg1: java.lang.String, arg2: com.linkedin.android.networking.interfaces.ResponseListener, arg3: android.content.Context, arg4: com.linkedin.android.networking.interfaces.RequestDelegate |  |
| [handleStatusCode](#1200c3fe370e284d) | arg0: int, arg1: com.linkedin.android.networking.request.AbstractRequest, arg2: com.linkedin.android.networking.interfaces.RawResponse, arg3: byte[] |  |
| [<init>](#c67ffd57059a9412) | arg0: com.linkedin.android.networking.NetworkClient, arg1: com.linkedin.android.networking.interfaces.RequestFactory, arg2: android.content.Context, arg3: com.linkedin.android.datamanager.DataRequestBodyFactory, arg4: com.linkedin.android.datamanager.DataResponseParserFactory, arg5: boolean |  |
| [createBodyRequest](#4f274f5fe810e3dd) | arg0: int, arg1: java.lang.String, arg2: boolean, arg3: java.util.Map, arg4: com.linkedin.data.lite.RecordTemplate, arg5: com.linkedin.android.infra.tos.ToSHttpNetwork |  |
| [createNetworkRequest](#4e2bc01a6a7e1bc7) | arg0: int, arg1: java.lang.String, arg2: boolean, arg3: com.linkedin.android.infra.tos.ToSHttpNetwork, arg4: android.content.Context, arg5: com.linkedin.android.networking.request.RequestDelegateBuilder |  |
| [dispatchNetworkRequest](#625ef3312a3ba12e) | arg0: com.linkedin.android.datamanager.DataRequest, arg1: com.linkedin.android.networking.request.AbstractRequest |  |
| [getTunnelRequestIfPossible](#6a5bcc996c1064b5) | arg0: com.linkedin.android.datamanager.DataRequest, arg1: com.linkedin.android.networking.request.AbstractRequest |  |
| [getAbsoluteRequest](#76a46aab5ec409f7) | arg0: int, arg1: java.lang.String, arg2: com.linkedin.android.networking.interfaces.ResponseListener, arg3: android.content.Context, arg4: com.linkedin.android.networking.interfaces.RequestDelegate |  |
| [getReadTimeout](#95a25e161f6bd750) | arg0: int, arg1: com.linkedin.android.networking.interfaces.RequestDelegate |  |
| [getRelativeRequest](#6f7fd8a3f77dca4d) | arg0: int, arg1: java.lang.String, arg2: com.linkedin.android.networking.interfaces.ResponseListener, arg3: android.content.Context, arg4: com.linkedin.android.networking.interfaces.RequestDelegate |  |
| [getCookiePolicy](#71d07d33221cbe3d) |  |  |
| [onFailureResponse](#c6b2f86d598dad83) | arg0: com.linkedin.android.networking.request.AbstractRequest, arg1: com.linkedin.android.networking.interfaces.RawResponse, arg2: com.linkedin.android.networking.NetworkRequestException |  |
| [ensurePages](#550edf3d6a6b5fd0) | arg0: int |  |
| [invokeSuspend](#955d32d78793177c) | arg0: java.lang.Object |  |
| [<init>](#ed0cfe7f2a43a7bc) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.infra.paging.PagedConfig, arg2: com.linkedin.android.infra.paging.DataManagerBackedFlowPagedResource$RequestConfigProvider, arg3: kotlin.coroutines.CoroutineContext, arg4: kotlinx.coroutines.CoroutineScope |  |
| [build](#b6002aa940048609) |  |  |
| [invokeSuspend](#47a6d4041ab8bd62) | arg0: java.lang.Object |  |
| [onPage$1](#04be1806a2856b1a) | arg0: int |  |
| [<init>](#4c2b58d5877b1499) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.infra.paging.PagedConfig, arg2: com.linkedin.android.infra.paging.DataManagerBackedFlowPagedResource$RequestConfigProvider, arg3: com.linkedin.android.infra.paging.LoadMorePredicate, arg4: com.linkedin.android.infra.paging.ModelIdProvider, arg5: com.linkedin.android.infra.paging.ModelFilter, arg6: com.linkedin.android.infra.paging.NextStartProvider, arg7: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg8: com.linkedin.android.architecture.rumtrack.RumContext, arg9: com.linkedin.android.datamanager.requestextra.RequestExtras, arg10: boolean, arg11: boolean, arg12: kotlinx.coroutines.flow.Flow, arg13: kotlin.coroutines.CoroutineContext, arg14: kotlinx.coroutines.CoroutineScope |  |
| [<init>](#e200dc0f1018f5b7) | arg0: com.linkedin.android.infra.paging.DataManagerBackedGraphQLStreamingPagedResource, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: int, arg5: int, arg6: com.linkedin.android.pegasus.gen.collection.CollectionTemplate, arg7: com.linkedin.android.liauthlib.sso.LiSSOHelper$1 |  |
| [getDataManagerRequest](#cbb7414758fa53df) |  |  |
| [<init>](#1479e363468bc2bb) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.rumclient.RUMClient, arg2: androidx.media3.ui.PlayerControlView$$ExternalSyntheticLambda0, arg3: com.linkedin.android.infra.threading.ReentrantExecutor, arg4: com.linkedin.android.infra.paging.PagedConfig, arg5: com.linkedin.android.infra.paging.DataManagerBackedGraphQLStreamingPagedResource$RequestProvider |  |
| [build$1](#d202c07cde0b0caf) |  |  |
| [<init>](#582e5e072e2d2246) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.rumclient.RUMClient, arg2: com.linkedin.android.infra.paging.PagedConfig, arg3: java.util.concurrent.Executor, arg4: com.linkedin.android.infra.threading.ReentrantExecutor, arg5: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg6: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg7: int, arg8: com.linkedin.android.infra.paging.DataManagerBackedGraphQLStreamingPagedResource$RequestProvider, arg9: com.linkedin.android.infra.paging.PaginationRumSessionIdProvider, arg10: com.linkedin.android.infra.paging.LoadMorePredicate, arg11: com.linkedin.android.infra.sdui.actions.PrefetchScreensActionHandler$$ExternalSyntheticLambda1, arg12: com.linkedin.android.infra.paging.ModelFilter, arg13: com.linkedin.android.feed.framework.repo.updates.UpdatesRepository$$ExternalSyntheticLambda0, arg14: com.linkedin.android.architecture.rumtrack.RumContext, arg15: com.linkedin.android.datamanager.requestextra.RequestExtras, arg16: boolean, arg17: boolean, arg18: boolean, arg19: boolean |  |
| [fetchDataFromPosition](#f811a95a81993273) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate, arg3: java.lang.String, arg4: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [onPage$1](#edcea5954a885c0e) | arg0: int |  |
| [build$1](#5eb6ab740cbf3922) |  |  |
| [build](#3fda761659c168e6) |  |  |
| [createFirstPageLiveData](#c70bca33a91eec15) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: java.lang.String |  |
| [setFirstPage](#73f9a59b76fd699d) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: java.lang.String |  |
| [<init>](#9a2fdf0f985de30e) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.infra.paging.PagedConfig, arg2: com.linkedin.android.infra.paging.RequestProviderBase, arg3: com.linkedin.android.infra.paging.LoadMorePredicate, arg4: com.linkedin.android.infra.paging.ModelIdProvider, arg5: com.linkedin.android.infra.paging.ModelFilter, arg6: com.linkedin.android.infra.paging.PaginationRumSessionIdProvider, arg7: com.linkedin.android.infra.paging.NextStartProvider, arg8: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg9: com.linkedin.android.architecture.rumtrack.RumContext, arg10: com.linkedin.android.datamanager.requestextra.RequestExtras, arg11: boolean, arg12: boolean, arg13: androidx.lifecycle.LiveData, arg14: int |  |
| [<init>](#d064af1d06f0898e) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.infra.paging.PagedConfig |  |
| [onActive](#9ef4d281bcf98cc8) |  |  |
| [loadFirstPage](#ffaada3689b60687) | arg0: int |  |
| [loadRange](#c54b36067686933b) | arg0: int, arg1: int, arg2: com.linkedin.data.lite.DataTemplate |  |
| [onFirstActive](#94b937752635909a) |  |  |
| [networkRequestDidEnd](#851b9c3e89881e68) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long, arg2: long, arg3: long, arg4: java.lang.String |  |
| [networkRequestDidEnd](#3fba6ff12cb25bee) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long, arg2: long, arg3: java.lang.String |  |
| [networkRequestWillStart](#b648e4e8662b9fc7) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [onDataResponseReceived](#72d5ca25fa112f89) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [setFabricId](#d029020fae8af8c6) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: java.lang.String |  |
| [setPopId](#490410cece206084) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: java.lang.String |  |
| [invoke](#ff48295959dfb8b8) | arg0: java.lang.Object | GROWTH_ONBOARDING_HANDLES_DASH, voyagerOrganizationDashCompanies.879f68513358de1bdff403b4ea20d1db, voyagerOrganizationDashLandingPageContents.cb5ff8c858b186df5ae7a1ce16ebe496 |
| [logSduiRequestStatus](#7ebac65555b78426) | arg0: boolean, arg1: java.lang.String, arg2: java.lang.String, arg3: int, arg4: java.util.Map |  |
| [invokeSuspend](#20dda638962381fc) | arg0: java.lang.Object |  |
| [invokeSuspend](#25e42ac1701e249f) | arg0: java.lang.Object |  |
| [restUri](#64612e91e5cf61f4) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: boolean |  |
| [invokeSuspend](#d027053969f400ba) | arg0: java.lang.Object |  |
| [invokeSuspend](#f1adc39ca9f5f9c6) | arg0: java.lang.Object |  |
| [access$removeActiveUploadAsync](#920c301996800f11) | arg0: com.linkedin.android.infra.sdui.actions.media.SduiMediaUploaderImpl, arg1: java.lang.String |  |
| [invoke](#915bd3b65cf07c93) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invoke](#8ee84f1db490ed42) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#f16f3ddb8aada86c) | arg0: java.lang.Object |  |
| [invoke](#d88f5605354cb1aa) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#711ad2f86028ccaf) | arg0: java.lang.Object |  |
| [invokeSuspend](#cbaf214a5cfd5904) | arg0: java.lang.Object |  |
| [KeepInitialTopPosition](#9cbea352d55af24d) | arg0: androidx.compose.foundation.lazy.LazyListState, arg1: boolean, arg2: androidx.compose.runtime.Composer, arg3: int |  |
| [invoke](#ffe231d889690677) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#92404bb5d215f6ef) | arg0: java.lang.Object |  |
| [create](#47af6204f5f91a6e) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invokeSuspend](#d78f4a43ad427d10) | arg0: java.lang.Object | voyagerLearningDashLearningCourses.1b96d1945f24bbf0a53738b492553e8a |
| [shouldOverrideUrlLoading](#2fc93b40e57826f8) | arg0: android.webkit.WebView, arg1: android.webkit.WebResourceRequest |  |
| [ImageAsset-flo8M7A](#aef971ef6f87c3b2) | arg0: com.linkedin.sdui.viewdata.image.ImageAssetViewData, arg1: androidx.compose.ui.Modifier, arg2: java.lang.String, arg3: androidx.compose.ui.graphics.Color, arg4: java.lang.Integer, arg5: java.lang.Integer, arg6: boolean, arg7: androidx.compose.runtime.Composer, arg8: int, arg9: int |  |
| [access$loadCues](#23fc48ecd8884d2a) | arg0: com.linkedin.sdui.viewdata.media.CaptionsFormViewData, arg1: com.linkedin.android.infra.sdui.components.video.VideoPlayerManager, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [BusinessCardCanvasBody](#dad7d26c85a634f8) | arg0: java.lang.String, arg1: boolean, arg2: kotlinx.collections.immutable.ImmutableList, arg3: boolean, arg4: boolean, arg5: java.lang.Object, arg6: kotlin.jvm.functions.Function4, arg7: com.linkedin.android.infra.sdui.components.moonshots.businesscard.BusinessCardFaceContentParams, arg8: java.lang.String, arg9: java.lang.String, arg10: kotlinx.collections.immutable.ImmutableList, arg11: boolean, arg12: com.linkedin.sdui.viewdata.text.TextModelViewData, arg13: java.lang.String, arg14: kotlinx.collections.immutable.ImmutableList, arg15: kotlin.jvm.functions.Function0, arg16: com.linkedin.android.infra.sdui.coroutines.CoroutineContexts, arg17: boolean, arg18: kotlin.jvm.functions.Function1, arg19: androidx.compose.ui.Modifier, arg20: boolean, arg21: androidx.compose.runtime.Composer, arg22: int |  |
| [BusinessCardComposeSurface](#89667254c6d5f8ae) | arg0: kotlinx.collections.immutable.ImmutableList, arg1: boolean, arg2: java.lang.String, arg3: boolean, arg4: boolean, arg5: boolean, arg6: com.linkedin.android.infra.sdui.components.moonshots.businesscard.CardQuaternion, arg7: com.linkedin.android.infra.sdui.components.moonshots.businesscard.BusinessCardMotionState, arg8: com.linkedin.android.infra.sdui.viewmodel.moonshots.businesscard.BusinessCardFaceRequest, arg9: float, arg10: boolean, arg11: kotlin.jvm.functions.Function1, arg12: kotlin.jvm.functions.Function0, arg13: kotlin.jvm.functions.Function0, arg14: androidx.compose.runtime.internal.ComposableLambdaImpl, arg15: androidx.compose.runtime.internal.ComposableLambdaImpl, arg16: androidx.compose.runtime.Composer, arg17: int, arg18: int |  |
| [writeSignatureMediaFile](#b73cd94da29bb649) | arg0: android.graphics.Bitmap, arg1: java.io.File |  |
| [SignatureDrawingCanvas](#9301beca426be2ff) | arg0: com.linkedin.android.infra.sdui.components.moonshots.signature.SignatureDrawingState, arg1: java.lang.String, arg2: androidx.compose.ui.Modifier, arg3: androidx.compose.runtime.Composer, arg4: int |  |
| [Tabs](#94e438472924b3e1) | arg0: com.linkedin.sdui.viewdata.tabs.TabsViewData, arg1: androidx.compose.ui.Modifier, arg2: androidx.compose.runtime.Composer, arg3: int |  |
| [GuardTextExpansion](#013f70605f92897f) | arg0: com.linkedin.sdui.viewdata.SduiComponentViewData, arg1: com.linkedin.sdui.viewdata.text.TextBlockViewData, arg2: androidx.compose.runtime.internal.ComposableLambdaImpl, arg3: androidx.compose.runtime.Composer, arg4: int |  |
| [RichTextEditor](#0c3af7b02e30d563) | arg0: com.linkedin.sdui.viewdata.textedit.RichTextEditorViewData, arg1: androidx.compose.ui.Modifier, arg2: com.linkedin.sdui.viewdata.textedit.MentionsConfig, arg3: androidx.compose.runtime.Composer, arg4: int, arg5: int |  |
| [invokeSuspend](#b2adaa8fa8e31c9a) | arg0: java.lang.Object |  |
| [ReCaptcha](#9c67ebb87ab44a8f) | arg0: com.linkedin.sdui.viewdata.thirdpartyintegrations.ReCaptchaViewData, arg1: androidx.compose.ui.Modifier, arg2: androidx.compose.runtime.Composer, arg3: int |  |
| [shouldOverrideUrlLoading](#dbd485c76a0cb9a1) | arg0: android.webkit.WebView, arg1: android.webkit.WebResourceRequest |  |
| [VideoSingleContent](#d766454491fb270b) | arg0: com.linkedin.sdui.viewdata.video.VideoSingleViewData, arg1: androidx.compose.ui.Modifier, arg2: boolean, arg3: androidx.compose.runtime.Composer, arg4: int |  |
| [provideShowOneClickCheckoutActionMappingInfo](#dd1986ab1ad00b11) | arg0: dagger.Lazy, arg1: com.linkedin.android.infra.navigation.NavigationController |  |
| [documentPlayerPool](#7956326862e9198d) | arg0: android.content.Context, arg1: com.linkedin.android.networking.NetworkClient, arg2: com.linkedin.android.networking.interfaces.RequestFactory, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: com.linkedin.android.infra.lix.LixHelper |  |
| [sduiEnvoyRouter](#35a3e0a3cea8a0e9) | arg0: com.linkedin.android.infra.sdui.lix.SduiLixHelper, arg1: com.linkedin.android.litrackinglib.metric.Tracker, arg2: java.util.Set |  |
| [sduiRequestFactory](#809cdcdf34b77c8d) | arg0: com.linkedin.android.infra.sdui.SduiNetworkConfig, arg1: com.linkedin.android.infra.lix.LixHelper, arg2: com.linkedin.android.infra.sdui.network.SduiEnvoyRouter, arg3: com.linkedin.android.infra.sdui.lix.SduiLixHelper |  |
| [invoke](#9929cbd480a1593b) | arg0: java.lang.Object |  |
| [invoke](#99ed2b2ccae62d6a) | arg0: java.lang.Object |  |
| [invoke](#c6bbf0704368c51a) | arg0: java.lang.Object |  |
| [mediaIngester](#2a23a4cbbb1c6af9) | arg0: android.content.Context, arg1: com.linkedin.android.networking.AppConfig, arg2: com.linkedin.android.networking.interfaces.NetworkEngine, arg3: com.linkedin.android.networking.interfaces.InternationalizationApi, arg4: com.linkedin.android.networking.interfaces.RequestFactory, arg5: com.linkedin.android.litrackinglib.metric.Tracker, arg6: com.linkedin.android.tracking.sensor.MetricsSensor, arg7: com.linkedin.android.media.ingester2.MediaIngesterConfig |  |
| [sduiRepository](#14cc3f16a5e68594) | arg0: com.linkedin.android.infra.sdui.network.StateHandler, arg1: com.linkedin.sdui.transformer.state.CollectionStateManager, arg2: com.linkedin.android.infra.sdui.SduiNetworkConfig, arg3: com.linkedin.android.infra.sdui.network.SduiRequestFactory, arg4: com.linkedin.android.infra.sdui.network.SduiNetworkClient, arg5: com.linkedin.android.rumclient.RumSessionProvider, arg6: com.linkedin.android.rumclient.RUMClient, arg7: com.linkedin.android.tracer.resourceload.NetworkResourceErrorClassifier, arg8: com.linkedin.android.tracer.resourceload.ResourceLoadTracer, arg9: com.linkedin.android.pem.PemTracker, arg10: com.linkedin.android.infra.crashreporter.CrashReporter, arg11: com.linkedin.android.infra.sdui.network.ClientInfoUtil, arg12: com.linkedin.android.infra.sdui.repo.SduiCacheRepository, arg13: com.linkedin.android.infra.sdui.repo.StateEvaluator, arg14: com.linkedin.android.infra.sdui.network.InternetConnectionMonitor, arg15: com.linkedin.android.infra.sdui.tracking.PageInstanceRegistry, arg16: com.linkedin.android.infra.sdui.tracking.SduiPerfTrackingHandler, arg17: com.linkedin.android.infra.sdui.tracking.SduiOtelTracer, arg18: com.linkedin.android.infra.sdui.lix.SduiLixHelper, arg19: com.linkedin.android.litrackinglib.metric.Tracker, arg20: com.linkedin.android.infra.sdui.network.RealtimeRequestHandler, arg21: com.linkedin.android.infra.sdui.repo.PemUtil, arg22: com.linkedin.android.infra.sdui.repo.SduiRawTemplateStore, arg23: android.os.Handler, arg24: com.linkedin.android.infra.sdui.repo.SduiEarlyScreenRequestSlot |  |
| [collectionStateManagerImpl](#8d62143baf8b48ab) | arg0: com.linkedin.android.infra.sdui.lix.SduiLixHelper, arg1: com.linkedin.android.infra.sdui.repo.CollectionIdStoreImpl, arg2: dagger.Lazy, arg3: com.linkedin.android.infra.sdui.repo.InMemoryCollectionStore, arg4: com.linkedin.android.infra.crashreporter.CrashReporter, arg5: com.linkedin.android.infra.sdui.action.CollectionActionDebugRecorder, arg6: com.linkedin.sdui.transformer.impl.template.ComponentSemanticKeyResolver |  |
| [diskBackedSduiTemplateStore](#84cd997681240096) | arg0: com.linkedin.android.infra.sdui.repo.InMemorySduiTemplateStore, arg1: dagger.Lazy, arg2: com.linkedin.android.infra.sdui.coroutines.CoroutineContexts |  |
| [inMemorySduiRawTemplateStore](#9c828485ff05473d) |  |  |
| [inMemorySduiTemplateStore](#ff87f4a8ca6ac0bd) | arg0: com.linkedin.android.infra.sdui.repo.InMemorySduiRawTemplateStore |  |
| [clientInfoUtil](#50a89a6061215d22) | arg0: android.content.Context, arg1: com.linkedin.android.networking.AppConfig, arg2: java.lang.String, arg3: com.linkedin.android.networking.interfaces.InternationalizationApi, arg4: com.linkedin.android.infra.shared.ThemeMVPManager, arg5: java.util.concurrent.ExecutorService |  |
| [grpcNetworkClient](#85cbe0e8f4054d15) | arg0: com.linkedin.android.infra.data.AppSharedPreferences, arg1: android.content.Context, arg2: com.linkedin.android.networking.interfaces.NetworkEngine, arg3: com.linkedin.android.networking.cookies.LinkedInHttpCookieManager, arg4: com.linkedin.android.networking.AppConfig, arg5: java.util.concurrent.ExecutorService |  |
| [StandardGrid-eHTjO5g](#6908dacf16dc5e68) | arg0: int, arg1: int, arg2: int, arg3: kotlin.jvm.functions.Function1, arg4: kotlin.jvm.functions.Function1, arg5: float, arg6: androidx.compose.ui.Modifier, arg7: androidx.compose.runtime.internal.ComposableLambdaImpl, arg8: androidx.compose.runtime.Composer, arg9: int |  |
| [onChange](#3cb22467528cb24c) | arg0: java.lang.String |  |
| [<clinit>](#b822a9caa20f7e8e) |  |  |
| [<clinit>](#6fa53f49c6ad326d) |  |  |
| [getClientArguments](#6112197dfa5d90e7) | arg0: proto.sdui.actions.requests.RequestedArguments, arg1: com.linkedin.android.infra.sdui.network.StateHandler, arg2: java.lang.String, arg3: java.util.Map, arg4: java.util.Set |  |
| [onReceive](#44f082891d87d58a) | arg0: android.content.Context, arg1: android.content.Intent |  |
| [getClientInfo](#2a4841e18ee9ed27) |  |  |
| [<init>](#0108f6d2c679b9b5) | arg0: int |  |
| [<clinit>](#67910739c5ce0196) |  |  |
| [access$logRoutingResult](#ae71b0bd1f8b96d7) | arg0: com.linkedin.android.infra.sdui.network.SduiEnvoyRouter, arg1: java.lang.String, arg2: java.lang.String, arg3: int, arg4: java.util.Map |  |
| [resolvePageKey](#aeecbd3400677e7a) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#11d5864e3bb12fef) | arg0: int |  |
| [<clinit>](#af4c13ff4e1a6d9d) |  |  |
| [getRestProxyRequest-BAHpl2s$default](#94046b419e3ab846) | arg0: com.linkedin.android.infra.sdui.network.SduiRequestFactory, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.google.protobuf.GeneratedMessageLite, arg6: com.linkedin.android.networking.interfaces.ResponseListener, arg7: com.linkedin.android.infra.sdui.repo.SduiNetworkPerfEventListener, arg8: kotlin.time.Duration, arg9: java.lang.String, arg10: int, arg11: int |  |
| [<clinit>](#6b747e2435692fdc) |  |  |
| [route](#ed05b00f1a9cb833) | arg0: java.lang.String, arg1: java.lang.String, arg2: boolean |  |
| [unregisterQueueKey](#dd5191bfb25ebbcc) | arg0: java.lang.String |  |
| [loadSnapshot](#84631a259e3cbbfc) | arg0: java.lang.String |  |
| [saveSnapshot](#7c0ee33bb3455e48) | arg0: java.lang.String, arg1: proto.sdui.actions.offline.PendingActionQueue |  |
| [processAction](#9381cb256d5e786a) | arg0: proto.sdui.actions.offline.PendingAction, arg1: java.lang.String, arg2: io.opentelemetry.context.Context, arg3: com.linkedin.android.infra.sdui.CloseableRegistry, arg4: kotlinx.coroutines.CoroutineScope, arg5: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [InitialContentLoadedAfterScreenDrawEffect](#fc95746ec7805ca2) | arg0: com.linkedin.android.infra.sdui.paging.LazyPagingItems, arg1: androidx.compose.runtime.Composer, arg2: int |  |
| [<init>](#8a821d5d9798c199) | arg0: com.linkedin.android.rumclient.RUMClient, arg1: com.linkedin.android.tracer.resourceload.NetworkResourceErrorClassifier, arg2: com.linkedin.android.tracer.resourceload.ResourceLoadTracer, arg3: com.linkedin.android.infra.crashreporter.CrashReporter |  |
| [prefetch$suspendImpl](#6d03e5c16ee417cf) | arg0: com.linkedin.android.infra.sdui.prefetch.SduiPrefetchHandler, arg1: java.lang.String, arg2: java.lang.String, arg3: com.google.protobuf.Struct, arg4: proto.sdui.actions.requests.RequestedArguments, arg5: com.linkedin.android.infra.sdui.CloseableRegistry, arg6: com.linkedin.android.infra.sdui.SduiRequestInfo, arg7: java.util.ArrayList, arg8: io.opentelemetry.context.Context, arg9: java.lang.String, arg10: java.lang.String, arg11: java.util.List, arg12: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [Presentation](#e704e2860c1179ac) | arg0: com.linkedin.sdui.viewdata.text.TextModelViewData, arg1: java.lang.String, arg2: com.linkedin.android.infra.sdui.renderers.ScreenNavigationComponents, arg3: boolean, arg4: com.linkedin.android.infra.sdui.renderers.PresentationProperties, arg5: boolean, arg6: boolean, arg7: boolean, arg8: java.lang.Object, arg9: androidx.compose.runtime.internal.ComposableLambdaImpl, arg10: androidx.compose.runtime.Composer, arg11: int |  |
| [SduiContent](#d4757e2d0a8be384) | arg0: boolean, arg1: com.linkedin.android.infra.sdui.renderers.PresentationProperties, arg2: androidx.lifecycle.LiveData, arg3: boolean, arg4: boolean, arg5: boolean, arg6: androidx.compose.runtime.Composer, arg7: int |  |
| [NestedScreen](#3d75ba84e974d873) | arg0: java.lang.String, arg1: androidx.compose.ui.Modifier, arg2: com.linkedin.android.infra.sdui.viewmodel.SduiViewModel, arg3: kotlin.jvm.functions.Function2, arg4: kotlin.jvm.functions.Function2, arg5: androidx.compose.runtime.Composer, arg6: int, arg7: int |  |
| [RenderRatioTimeoutEffect](#79f71451c0049575) | arg0: com.linkedin.android.infra.sdui.tracking.rum.RenderRatioGate, arg1: androidx.compose.runtime.Composer, arg2: int |  |
| [StagedUiWarmingWithMockData](#7fbf5f9f4f48926b) | arg0: kotlin.jvm.functions.Function0, arg1: kotlin.jvm.functions.Function0, arg2: androidx.compose.runtime.Composer, arg3: int |  |
| [prepare](#0d57a8b9fcdf71a4) | arg0: androidx.fragment.app.Fragment, arg1: androidx.fragment.app.Fragment, arg2: java.util.List, arg3: java.lang.String, arg4: java.lang.String, arg5: boolean, arg6: kotlin.jvm.functions.Function0, arg7: kotlin.jvm.functions.Function0 |  |
| [NavigationSharedElementIdentity](#1ea409f56e30f588) | arg0: com.linkedin.sdui.viewdata.SduiComponentViewData, arg1: com.linkedin.android.infra.sdui.renderers.animation.NavigationSharedElementRegistry, arg2: kotlin.jvm.functions.Function2, arg3: androidx.compose.runtime.Composer, arg4: int |  |
| [NavigationSharedElementLoadingState](#c44e1a3c8c18e60d) | arg0: boolean, arg1: androidx.compose.runtime.Composer, arg2: int |  |
| [navigationSharedElementCapture](#0eff109304dc9451) | arg0: int, arg1: androidx.compose.runtime.Composer, arg2: androidx.compose.ui.Modifier, arg3: com.linkedin.sdui.viewdata.SduiComponentViewData |  |
| [navigationSharedElementExclusion](#16292ce71f7d8e68) | arg0: int, arg1: androidx.compose.runtime.Composer, arg2: androidx.compose.ui.Modifier, arg3: com.linkedin.sdui.viewdata.SduiComponentViewData |  |
| [invokeSuspend](#f9ee6cf17f0e912d) | arg0: java.lang.Object |  |
| [invoke](#314a071cb7d57e31) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invokeSuspend](#4f2d05aee2e92a71) | arg0: java.lang.Object |  |
| [invoke](#bfb2c2be031054d7) | arg0: androidx.compose.ui.input.pointer.PointerInputScope, arg1: kotlin.coroutines.Continuation |  |
| [create](#a26385b688fc62e5) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#1f930f2524c9276a) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invoke](#1921ec5b1a04ba3a) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object, arg4: java.lang.Object, arg5: java.lang.Object |  |
| [invokeSuspend](#5f41762d56fc092d) | arg0: java.lang.Object |  |
| [invokeSuspend](#8310f140d0d7e272) | arg0: java.lang.Object |  |
| [emit](#ac59678cd4f19441) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invokeSuspend](#2d22b1f4bfc4b9cb) | arg0: java.lang.Object |  |
| [invokeSuspend](#91f723f889dae0b8) | arg0: java.lang.Object |  |
| [<init>](#82578489aa5df387) | arg0: kotlinx.coroutines.flow.Flow, arg1: boolean, arg2: kotlinx.coroutines.flow.Flow, arg3: long, arg4: com.linkedin.android.infra.sdui.CloseableRegistry, arg5: com.linkedin.android.infra.sdui.repo.SduiRepository$$ExternalSyntheticLambda8, arg6: com.linkedin.android.infra.sdui.repo.SduiRepository$$ExternalSyntheticLambda8, arg7: kotlinx.coroutines.CompletableDeferredImpl, arg8: com.linkedin.android.infra.sdui.view.SduiFragment$$ExternalSyntheticLambda12 |  |
| [<init>](#780e4b69ad950fad) | arg0: int |  |
| [<clinit>](#0e6dc068fb09ded6) |  |  |
| [clear](#222dc41af877d48c) | arg0: java.lang.String, arg1: io.opentelemetry.context.Context |  |
| [clearPageAtIndex](#15f23e677f2d4112) | arg0: java.lang.String, arg1: int, arg2: io.opentelemetry.context.Context |  |
| [readCollectionIds](#65c346e93b4b9ad8) | arg0: int, arg1: java.lang.String |  |
| [readNextIndex](#1fa4eed86c7552cb) | arg0: java.lang.String |  |
| [removeItem](#555ca945f6f02da5) | arg0: io.opentelemetry.context.Context, arg1: java.lang.String, arg2: java.lang.String |  |
| [writeCollectionIds](#abf137403e5104ca) | arg0: java.lang.String, arg1: int, arg2: java.util.List, arg3: io.opentelemetry.context.Context |  |
| [writeNextIndex](#fa90a15738a61674) | arg0: java.lang.String, arg1: int, arg2: io.opentelemetry.context.Context |  |
| [<clinit>](#8edc40752fedd500) |  |  |
| [invokeSuspend](#024c715728babe43) | arg0: java.lang.Object |  |
| [access$hydratePersistedTemplates](#cfec190257d11f9b) | arg0: com.linkedin.android.infra.sdui.repo.DiskBackedSduiTemplateStore, arg1: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [ensureRawTemplatesAvailable](#b2bc699609c7e0b8) | arg0: java.util.Set |  |
| [getOrCompileTemplate](#c6de8c0cd1c491ef) | arg0: long, arg1: com.linkedin.sdui.ScreenContext, arg2: kotlinx.coroutines.android.HandlerContext$$ExternalSyntheticLambda2 |  |
| [getRawTemplate](#7438b1d3e58d63cf) | arg0: long |  |
| [getTemplateUsages](#807375a8fc513efc) | arg0: com.linkedin.sdui.ScreenContext |  |
| [hasTemplate](#e5b05f7d1d7e1399) | arg0: long |  |
| [persistRawTemplates](#703e7464149ca801) | arg0: java.util.Set, arg1: kotlin.jvm.functions.Function1 |  |
| [putRawTemplates](#e347a04fc146812a) | arg0: java.util.LinkedHashMap |  |
| [recordTemplateUsage](#f96762f21f333416) | arg0: long, arg1: com.linkedin.sdui.ScreenContext, arg2: java.lang.String |  |
| [invoke](#445c0c1ca9ecc046) | arg0: java.lang.Object |  |
| [transform](#f54b9275d76f5f3c) | arg0: proto.sdui.components.core.Component, arg1: proto.frontendinfra.ResponseContext |  |
| [clear](#d3e7aec5fdd3c861) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: io.opentelemetry.context.Context |  |
| [moveItemToCollection](#af7aa2883e00dc96) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: com.linkedin.android.infra.sdui.state.StateKey, arg2: java.lang.String, arg3: com.linkedin.sdui.transformer.state.ItemAddedPosition, arg4: java.lang.String, arg5: io.opentelemetry.context.Context, arg6: java.lang.String |  |
| [removeAfter](#ad00b0a07f0f7fbd) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.lang.String, arg2: io.opentelemetry.context.Context |  |
| [removeBefore](#471875d07f64ef5a) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.lang.String, arg2: io.opentelemetry.context.Context |  |
| [upsertAt](#15f1059d7540747d) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.util.List, arg2: io.opentelemetry.context.Context, arg3: com.linkedin.sdui.transformer.state.ItemAddedPosition, arg4: java.lang.String, arg5: java.lang.String |  |
| [ensureRawTemplatesAvailable](#72a2ef4affbe683c) | arg0: java.util.Set |  |
| [getOrCompileTemplate](#325f3deac6d7d78b) | arg0: long, arg1: com.linkedin.sdui.ScreenContext, arg2: kotlinx.coroutines.android.HandlerContext$$ExternalSyntheticLambda2 |  |
| [getRawTemplate](#d613df5a6c41b410) | arg0: long |  |
| [getTemplateUsages](#bcd78c437c89cf51) | arg0: com.linkedin.sdui.ScreenContext |  |
| [hasTemplate](#4f08351654ce7cfe) | arg0: long |  |
| [persistRawTemplates](#1625fee1c10a7e80) | arg0: java.util.Set, arg1: kotlin.jvm.functions.Function1 |  |
| [putRawTemplates](#d5a2597d42dfa7b9) | arg0: java.util.LinkedHashMap |  |
| [recordTemplateUsage](#a5deed657cc1e69d) | arg0: long, arg1: com.linkedin.sdui.ScreenContext, arg2: java.lang.String |  |
| [<init>](#4e2894549789bc56) | arg0: com.linkedin.android.infra.sdui.repo.AppConfigScreenLoadingData, arg1: java.lang.String |  |
| [hashCode](#1cb39d203b3498e8) |  |  |
| [<clinit>](#14c766e378506da3) |  |  |
| [<init>](#d9d7062cbb87b0b8) |  |  |
| [<init>](#52a2f75e3700968e) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedAppConfigLookup$Reason |  |
| [<init>](#d46b9efec626c48a) | arg0: int |  |
| [<init>](#52414a64102b5a52) | arg0: int |  |
| [<clinit>](#e87d9bf57e4893e4) |  |  |
| [<init>](#35c3e396e61eabba) | arg0: int |  |
| [<clinit>](#081c3acd2424955f) |  |  |
| [<clinit>](#86ffe7ee55422d6d) |  |  |
| [create](#a3533b62af2f952d) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#e5812b86c6a2cdea) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [create](#81cc547d8a2c2564) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#d98066f5768fc676) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#fefd2916aaba0e6a) | arg0: java.lang.Object |  |
| [create](#daf0f4caf4d43a06) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#59a6442f332b0248) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#7f3743dc67ad6045) | arg0: java.lang.Object |  |
| [create](#4b51962edd2edde0) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#9274ccb6e0131d7f) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#1f8ce29c6b7c1308) | arg0: java.lang.Object |  |
| [<clinit>](#275baff6edee57ff) |  |  |
| [access$deleteComponents](#00f2d60c61e36024) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionStoreImpl, arg1: com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey, arg2: java.util.List |  |
| [access$persistIdsToDisk](#51c1e13978664e23) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionStoreImpl, arg1: java.lang.String, arg2: java.util.List, arg3: io.opentelemetry.context.Context |  |
| [clear](#6d3d00ce29399ade) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: io.opentelemetry.context.Context |  |
| [clearMetadata](#62c2a85ba7747418) | arg0: com.linkedin.android.infra.sdui.state.StateKey |  |
| [collectionCacheKey](#84e0a519c6841ffd) | arg0: com.linkedin.android.infra.sdui.state.StateKey |  |
| [collectionCacheKeyForWrite](#60dfad4273041206) | arg0: com.linkedin.android.infra.sdui.state.StateKey |  |
| [getAllItems](#e0e18ddf01d4d3e1) | arg0: com.linkedin.android.infra.sdui.state.StateKey |  |
| [getAllItemsLocked](#b44fffa62d61b433) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey |  |
| [getItemIds](#5d140aee3d9d61ef) | arg0: com.linkedin.android.infra.sdui.state.StateKey |  |
| [getPersistedCollectionKeys](#c7f0f4550a72bf0a) | arg0: java.lang.String |  |
| [loadIdsIfCached](#f662ad68742ae34c) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey |  |
| [moveItem](#9aa6a647ad89c5e5) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: int, arg2: int, arg3: io.opentelemetry.context.Context |  |
| [moveItemToCollection](#1d8d8c463ddcf3dd) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: com.linkedin.android.infra.sdui.state.StateKey, arg2: java.lang.String, arg3: com.linkedin.sdui.transformer.state.ItemAddedPosition, arg4: java.lang.String, arg5: io.opentelemetry.context.Context, arg6: java.lang.String |  |
| [persistMetadata](#d8de446cc54bfe97) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.util.Set, arg2: com.linkedin.android.infra.sdui.components.DividerKt$$ExternalSyntheticLambda1 |  |
| [persistSnapshot$default](#4a461daa2fd10c24) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionStoreImpl, arg1: com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey, arg2: java.util.List, arg3: java.util.List, arg4: io.opentelemetry.context.Context, arg5: java.lang.String, arg6: int |  |
| [purgeFromDisk](#55565d2e1e495366) | arg0: com.linkedin.android.infra.sdui.state.StateKey |  |
| [readAllIds](#8195bda47fc640f8) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey |  |
| [readMetadataKeys](#a62bf287b35cf2ee) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey |  |
| [readNamespaceMembers](#d28bd90b60ed2d97) | arg0: java.lang.String |  |
| [removeAfter](#5b62054d53365dcc) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.lang.String, arg2: io.opentelemetry.context.Context |  |
| [removeBefore](#a985ea5391b681e5) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.lang.String, arg2: io.opentelemetry.context.Context |  |
| [removeItem](#24bcf3b7789fe525) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.lang.String, arg2: io.opentelemetry.context.Context |  |
| [removePendingComponents](#9b19d8751bc7da30) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey, arg1: java.util.List |  |
| [updateNamespaceMembership](#a0b9977b81305280) | arg0: com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey, arg1: boolean |  |
| [upsertAt](#c9901ecd75144f8b) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.util.List, arg2: io.opentelemetry.context.Context, arg3: com.linkedin.sdui.transformer.state.ItemAddedPosition, arg4: java.lang.String, arg5: java.lang.String |  |
| [apply](#2efafc415efab7d7) | arg0: java.lang.Object |  |
| [invoke](#c23f4091918e177a) | arg0: java.lang.Object |  |
| [enqueueRequest](#e1c0aabb2273fc8e) |  |  |
| [onFailure](#8241743c607a90a2) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map, arg3: java.io.IOException |  |
| [onSuccess](#d22b4fe0d7c12dc5) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map |  |
| [parseErrorResponse](#02f9b27d8e790e0a) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#0f3ace66900456ef) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [create](#39f3c6307235399f) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#406991742a2877ab) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#b404e7899c5d04d8) | arg0: java.lang.Object |  |
| [connect](#09a7e474eb076f92) |  |  |
| [invoke](#471f1dfb8d70e237) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invoke](#9c9bce9c12836687) | arg0: java.lang.Object |  |
| [run](#c7798eaf5fffa61c) |  |  |
| [invoke](#192b3337f92aada7) | arg0: java.lang.Object |  |
| [<clinit>](#239716aba1119326) |  |  |
| [create](#55aaff50cd8fce54) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#dc6801fad808fc46) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#16defb81042ff7ec) | arg0: java.lang.Object |  |
| [<clinit>](#220378769d6f4b74) |  |  |
| [<clinit>](#de5c71871cc3934a) |  |  |
| [invoke](#f64ab94bbf0c625d) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [<clinit>](#2f84c00c88cfb844) |  |  |
| [<clinit>](#ce07ee9a2d8ff750) |  |  |
| [decompressIfNeeded](#a6fd24d96ac29c79) | arg0: java.nio.ByteBuffer, arg1: java.lang.String |  |
| [getBatchFromCache$default](#5b71732ad0d30e4b) | arg0: com.linkedin.android.infra.sdui.repo.SduiCacheRepository, arg1: java.util.List, arg2: java.lang.Object, arg3: java.util.Map, arg4: androidx.compose.material.TabKt$$ExternalSyntheticLambda0, arg5: kotlin.jvm.functions.Function1, arg6: int |  |
| [getBatchFromCache](#cb70265790dbe256) | arg0: java.util.List, arg1: java.lang.Object, arg2: java.util.Map, arg3: kotlin.jvm.functions.Function3, arg4: kotlin.jvm.functions.Function1 |  |
| [getCollectionDataFromCache](#02ab7c50d98ff279) | arg0: io.opentelemetry.context.Context, arg1: java.lang.String, arg2: java.lang.String |  |
| [getFromCache](#60979de4b4b8ec98) | arg0: java.lang.String, arg1: kotlin.jvm.functions.Function1 |  |
| [getScreenImmediate](#7cd04ef7c6578441) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.sdui.data.ComponentTransformer, arg4: com.linkedin.sdui.data.TrackingTransformer, arg5: com.linkedin.android.architecture.data.RequestMetadata, arg6: com.linkedin.android.infra.sdui.CloseableRegistry, arg7: com.google.protobuf.Struct, arg8: java.lang.String, arg9: java.util.List |  |
| [getTemplateAwareFromCache](#d05bb50c066774f4) | arg0: java.lang.String, arg1: kotlin.jvm.functions.Function1 |  |
| [readBatchFromCacheWithOutcomes](#50391f240bea510b) | arg0: java.util.ArrayList, arg1: kotlin.jvm.functions.Function1 |  |
| [readFromCacheWithoutStateValidation$infra_sdui_repo](#0f1b44f1dadd3ff6) | arg0: java.lang.String, arg1: kotlin.jvm.functions.Function1 |  |
| [reportBatchWriteFailure](#482381769b4fa762) | arg0: java.io.IOException, arg1: long, arg2: long, arg3: int, arg4: int, arg5: java.lang.String |  |
| [serializeRenderable](#694089dd22f8aff0) | arg0: com.google.protobuf.GeneratedMessageLite |  |
| [serializeStateUpdateEntries](#d4af88a9f7aeaddf) | arg0: java.util.ArrayList, arg1: java.util.List |  |
| [setServedScreenId](#d563e6502f71c036) | arg0: io.opentelemetry.api.trace.Span, arg1: proto.sdui.ScreenResponse, arg2: java.lang.String |  |
| [writeBatchToCache$default](#c377e72efe09c8f0) | arg0: com.linkedin.android.infra.sdui.repo.SduiCacheRepository, arg1: java.util.List, arg2: kotlin.jvm.functions.Function1, arg3: kotlin.jvm.functions.Function2, arg4: kotlin.jvm.functions.Function2, arg5: io.opentelemetry.context.Context, arg6: kotlin.jvm.functions.Function1, arg7: java.util.Collection, arg8: java.lang.String, arg9: int |  |
| [writeBatchToCache$lambda$1$finish](#690b02db846eabd9) | arg0: com.linkedin.android.infra.sdui.repo.SduiCacheRepository, arg1: java.util.concurrent.atomic.AtomicReference, arg2: java.util.ArrayList, arg3: io.opentelemetry.api.trace.Span, arg4: com.linkedin.android.infra.sdui.repo.SduiRepository$$ExternalSyntheticLambda10, arg5: java.lang.Throwable, arg6: long |  |
| [writeCollectionDataToCache](#b6332dfbdb0f2de2) | arg0: java.lang.String, arg1: java.lang.String, arg2: proto.sdui.PageResponse, arg3: io.opentelemetry.context.Context |  |
| [writeScreenDataToCache](#3c75647ab10fb728) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: proto.sdui.ScreenResponse, arg4: com.google.protobuf.Struct |  |
| [writeToCache$default](#f36ac9ae6efe3a24) | arg0: int, arg1: com.linkedin.android.infra.sdui.repo.SduiCacheRepository, arg2: io.opentelemetry.context.Context, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String |  |
| [writeToCache$default](#9ab913900200d076) | arg0: com.linkedin.android.infra.sdui.repo.SduiCacheRepository, arg1: java.lang.String, arg2: com.google.protobuf.GeneratedMessageLite, arg3: io.opentelemetry.context.Context, arg4: com.linkedin.android.infra.sdui.reorderable.DraggableKt$$ExternalSyntheticLambda3, arg5: java.lang.String, arg6: int |  |
| [writeToCache](#c5f608126c7a6018) | arg0: java.lang.String, arg1: com.google.protobuf.GeneratedMessageLite, arg2: io.opentelemetry.context.Context, arg3: kotlin.jvm.functions.Function1, arg4: java.lang.String |  |
| [invoke](#76958cc76ace2bc0) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object |  |
| [<init>](#f9ba08a3d08db936) | arg0: com.linkedin.android.infra.sdui.repo.SduiEarlyScreenRequestKey, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: int |  |
| [createEarlyScreenRequestKey](#336972e67dcb10dc) | arg0: android.os.Bundle |  |
| [<init>](#24b67cb12a7392f7) | arg0: com.linkedin.android.infra.sdui.pem.SduiTracerListener, arg1: com.linkedin.android.infra.sdui.pem.SduiNetworkRequestKey, arg2: com.linkedin.android.infra.sdui.repo.SduiRepositoryPerfListenerImpl |  |
| [networkMetricsReceived](#ca595bbcf6845cf5) | arg0: com.linkedin.android.networking.engines.cronet.CronetNetworkMetrics |  |
| [ensureRawTemplatesAvailable](#1c0fbf577f6c035a) | arg0: java.util.Set |  |
| [invoke](#77ad6fc1c28f2a6f) | arg0: java.lang.Object |  |
| [invoke](#cf1117c9b93d62d7) |  |  |
| [invoke](#7e986185634eadec) |  |  |
| [invoke](#5ae3545bb044b049) | arg0: java.lang.Object |  |
| [invoke](#27e61335b71f6520) | arg0: java.lang.Object |  |
| [<clinit>](#8a8fe7591c6861c2) |  |  |
| [<init>](#d0661d0adb5c795c) |  |  |
| [<clinit>](#ed740bcab0c1d311) |  |  |
| [<clinit>](#9412c7765f01b7b6) |  |  |
| [<clinit>](#a824c9702f06aa9f) |  |  |
| [<clinit>](#777ba55e26292471) |  |  |
| [invokeSuspend](#681ee8b107c8e7bc) | arg0: java.lang.Object |  |
| [emit](#63b3026862c8b016) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [collect](#ddf7e87811ee831e) | arg0: kotlinx.coroutines.flow.FlowCollector, arg1: kotlin.coroutines.Continuation |  |
| [<clinit>](#b40c58cc0737cffd) |  |  |
| [<clinit>](#86358196a878c3a3) |  |  |
| [<clinit>](#15a4ba723d078bb7) |  |  |
| [<clinit>](#efcdf05251eef932) |  |  |
| [<clinit>](#89e4626ca32e9486) |  |  |
| [<clinit>](#f9951b4940ac185e) |  |  |
| [<clinit>](#c7440db5d9f7d5c5) |  |  |
| [<clinit>](#d51da65f49415577) |  |  |
| [<clinit>](#1e7104ef58838a98) |  |  |
| [<clinit>](#2aea192f0168958e) |  |  |
| [<clinit>](#e7de3c24617f0668) |  |  |
| [create](#8854508abc5d758e) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#4d3e2e81c354472e) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#310cdf3416d3e9e1) | arg0: java.lang.Object |  |
| [create](#c7b4e65353cba720) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#951ec46e5e715d26) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#032e52a1088ffc81) | arg0: java.lang.Object |  |
| [create](#76da5963b05a66a5) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#7e7915febc2e8fc5) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#d832397ff3611e70) | arg0: java.lang.Object |  |
| [invokeSuspend](#75caccfef4cc0965) | arg0: java.lang.Object |  |
| [emit](#817faf7a465db8ed) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [create](#c52d1d74ed753d0a) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#7ce053beec939ef6) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#364445d8e1ca4657) | arg0: java.lang.Object |  |
| [<clinit>](#4511d6df04745444) |  |  |
| [<clinit>](#d56bbc2ccee6a680) |  |  |
| [<clinit>](#4ba094a7a757fe04) |  |  |
| [<clinit>](#de813b2f12d82136) |  |  |
| [<clinit>](#4437157718d70a03) |  |  |
| [invoke](#4e0f489659bb9aa7) |  |  |
| [onFailure](#4f777110a0041c11) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map, arg3: java.io.IOException |  |
| [onSuccess](#9c95aead16dd6f3b) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map |  |
| [parseErrorResponse](#b18facebc21761b4) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#918790076000174c) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [setTreeId$1](#e6fb8db420d95b40) | arg0: java.lang.String |  |
| [create](#a6be4416dd7eea09) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#3839863f07bf9d5d) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend$createRequest](#32410208b04b227d) | arg0: kotlinx.coroutines.channels.ProducerScope, arg1: com.linkedin.android.infra.sdui.repo.SduiRepository, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.sdui.pem.SduiNetworkRequestKey, arg5: boolean, arg6: java.lang.String, arg7: java.lang.String, arg8: java.lang.String, arg9: com.google.protobuf.GeneratedMessageLite, arg10: proto.sdui.common.RequestMetadata, arg11: int, arg12: io.opentelemetry.context.Context, arg13: com.linkedin.android.architecture.data.RequestMetadata, arg14: java.lang.String, arg15: kotlin.jvm.functions.Function2, arg16: kotlin.jvm.internal.Ref$IntRef, arg17: int, arg18: kotlin.jvm.internal.Ref$ObjectRef, arg19: kotlin.jvm.functions.Function0, arg20: java.lang.String, arg21: java.lang.String, arg22: com.linkedin.sdui.data.ComponentTransformer, arg23: com.linkedin.android.litrackingcompose.ui.ViewNameHierarchyNode, arg24: com.linkedin.sdui.data.TrackingTransformer, arg25: kotlin.jvm.functions.Function1, arg26: kotlin.jvm.functions.Function1 |  |
| [invokeSuspend](#5bff3438de758e9f) | arg0: java.lang.Object |  |
| [<clinit>](#de9192fab5e837b1) |  |  |
| [invoke](#05159eb194ad0a58) | arg0: java.lang.Object |  |
| [onFailure](#7618d1287123182a) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map, arg3: java.io.IOException |  |
| [onSuccess](#917b39e50ea2fdc2) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map |  |
| [parseErrorResponse](#96de75d42b7aa448) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#ce6f92bc8d917955) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [create](#c1cc24c9416525ea) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#97d51008ff46dc83) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#ed66c9a55d2e82e7) | arg0: java.lang.Object |  |
| [<clinit>](#e8f1db6e6368a66e) |  |  |
| [onFailure](#6fdb434f06072166) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map, arg3: java.io.IOException |  |
| [onSuccess](#782a860422b704af) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map |  |
| [parseErrorResponse](#23c572b38c22e1d4) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#1fe8663850764dd8) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [create](#14405e6f39f7409a) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#d99d5314d610704b) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#b93bd3b169ed9b8e) | arg0: java.lang.Object |  |
| [invokeSuspend](#83971b46056fa696) | arg0: java.lang.Object |  |
| [invokeSuspend](#37c54bf5b79c7ae5) | arg0: java.lang.Object |  |
| [emit](#06bf4929817079f2) | arg0: com.linkedin.android.architecture.data.Resource, arg1: kotlin.coroutines.Continuation |  |
| [emit](#79f6e438e67aedfb) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [create](#1245e252e663c2fa) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#2f105296a0a3b0e7) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#0e900f8a0bacf31b) | arg0: java.lang.Object |  |
| [access$invokeSuspend$emitUnsatisfiedActions](#801c162c1c8bd770) | arg0: com.linkedin.android.infra.sdui.repo.StreamingExpectationState, arg1: com.linkedin.android.infra.sdui.repo.SduiRepository, arg2: kotlin.jvm.functions.Function2, arg3: com.linkedin.android.liauthlib.sso.LiSSOHelper$1, arg4: java.lang.String, arg5: com.linkedin.android.infra.sdui.repo.SduiRepository$primaryThenActionsStream$1$job$1 |  |
| [create](#8e73d8b00d485353) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#4930fc9d7dd39867) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#c2f63ff8e2c8e8bc) | arg0: java.lang.Object |  |
| [<init>](#6eec042862fb0c58) | arg0: com.linkedin.android.infra.sdui.network.StateHandler, arg1: com.linkedin.sdui.transformer.state.CollectionStateManager, arg2: com.linkedin.android.infra.sdui.SduiNetworkConfig, arg3: com.linkedin.android.infra.sdui.network.SduiRequestFactory, arg4: com.linkedin.android.infra.sdui.network.SduiNetworkClient, arg5: com.linkedin.android.rumclient.RumSessionProvider, arg6: com.linkedin.android.rumclient.RUMClient, arg7: com.linkedin.android.tracer.resourceload.NetworkResourceErrorClassifier, arg8: com.linkedin.android.tracer.resourceload.ResourceLoadTracer, arg9: com.linkedin.android.pem.PemTracker, arg10: com.linkedin.android.infra.crashreporter.CrashReporter, arg11: com.linkedin.android.infra.sdui.network.ClientInfoUtil, arg12: com.linkedin.android.infra.sdui.repo.SduiCacheRepository, arg13: com.linkedin.android.infra.sdui.repo.StateEvaluator, arg14: com.linkedin.android.infra.sdui.network.InternetConnectionMonitor, arg15: com.linkedin.android.infra.sdui.tracking.PageInstanceRegistry, arg16: com.linkedin.android.infra.sdui.tracking.SduiPerfTrackingHandler, arg17: com.linkedin.android.infra.sdui.tracking.SduiOtelTracer, arg18: com.linkedin.android.infra.sdui.lix.SduiLixHelper, arg19: com.linkedin.android.litrackinglib.metric.Tracker, arg20: com.linkedin.android.infra.sdui.network.RealtimeRequestHandler, arg21: com.linkedin.android.infra.sdui.repo.PemUtil, arg22: com.linkedin.android.infra.sdui.repo.SduiRawTemplateStore, arg23: android.os.Handler, arg24: com.linkedin.android.infra.sdui.repo.SduiEarlyScreenRequestSlot |  |
| [access$enqueueRequest](#6a7a5dc093056233) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: com.linkedin.android.networking.request.AbstractRequest |  |
| [access$handlePrimaryStreamResponse](#0d6837a874add787) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: com.google.protobuf.GeneratedMessageLite, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.infra.sdui.CloseableRegistry |  |
| [access$httpError](#747e248809ddebfb) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: com.linkedin.android.networking.interfaces.RawResponse |  |
| [access$parseStreamPrimaryResponse](#59902c757127c5d9) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: com.google.protobuf.GeneratedMessageLite, arg2: kotlin.jvm.functions.Function0, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.sdui.data.ComponentTransformer, arg8: com.linkedin.android.litrackingcompose.ui.ViewNameHierarchyNode, arg9: com.linkedin.sdui.data.TrackingTransformer |  |
| [access$prepareStreamActionResponse](#a03673cb694a28ab) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: proto.sdui.ActionResponse, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.infra.sdui.CloseableRegistry |  |
| [access$recordTreeId](#ba0f385744d8ba29) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String |  |
| [buildCoordinatedScreenRequest](#11b18daa9ba2794e) | arg0: java.lang.String, arg1: com.google.protobuf.Struct, arg2: java.util.List, arg3: java.util.List, arg4: proto.sdui.common.RequestMetadata, arg5: com.linkedin.android.infra.sdui.SduiRequestInfo |  |
| [cacheSharedTemplates](#fde23dd9262a83b3) | arg0: com.google.protobuf.GeneratedMessageLite |  |
| [executeActionInBackground](#31eb184b93427f9a) | arg0: java.lang.String, arg1: java.lang.String, arg2: proto.sdui.ActionRequest, arg3: java.lang.String, arg4: io.opentelemetry.context.ArrayBasedContext, arg5: com.linkedin.android.infra.sdui.CloseableRegistry, arg6: kotlin.jvm.functions.Function2 |  |
| [frontEndContext](#35d4ff5e485d3f49) | arg0: com.linkedin.android.infra.sdui.SduiRequestInfo |  |
| [getAppConfig](#874dc5376b17f870) | arg0: com.linkedin.android.infra.sdui.viewmodel.SduiTrackingTransformer, arg1: java.lang.String |  |
| [getCacheConfiguration](#69f5fddc17f45a29) | arg0: com.google.protobuf.Struct, arg1: java.lang.String |  |
| [getScreen$default](#f8f379663b84027d) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: java.lang.String, arg2: com.google.protobuf.Struct, arg3: java.util.List, arg4: java.util.List, arg5: proto.sdui.common.RequestMetadata, arg6: java.lang.String, arg7: com.linkedin.android.infra.sdui.viewmodel.EagerComponentTransformer, arg8: com.linkedin.sdui.data.TrackingTransformer, arg9: java.lang.String, arg10: com.linkedin.android.infra.sdui.SduiRequestInfo, arg11: com.linkedin.android.infra.sdui.CloseableRegistry, arg12: java.util.List, arg13: com.linkedin.android.liauthlib.sso.LiSSOHelper$1, arg14: com.linkedin.android.infra.sdui.viewmodel.SduiViewModel$$ExternalSyntheticLambda17, arg15: int |  |
| [getScreenStream](#fc8fc8b8d5d90541) | arg0: java.lang.String, arg1: proto.sdui.ScreenRequest, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.lang.String, arg5: proto.sdui.common.RequestMetadata, arg6: com.linkedin.android.infra.sdui.viewmodel.EagerComponentTransformer, arg7: com.linkedin.sdui.data.TrackingTransformer, arg8: com.linkedin.android.infra.sdui.CloseableRegistry, arg9: com.linkedin.android.liauthlib.sso.LiSSOHelper$1, arg10: kotlin.jvm.functions.Function1, arg11: kotlin.jvm.functions.Function2 |  |
| [knownTemplateIdsForRequest](#5d14f29c5f383058) |  |  |
| [makeNetworkCall$default](#f9259e22883686ef) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: com.google.protobuf.GeneratedMessageLite, arg4: java.lang.String, arg5: java.lang.String, arg6: kotlin.jvm.functions.Function0, arg7: proto.sdui.common.RequestMetadata, arg8: com.linkedin.android.tracking.v2.event.PageInstance, arg9: java.lang.String, arg10: java.lang.String, arg11: com.linkedin.sdui.data.ComponentTransformer, arg12: com.linkedin.android.litrackingcompose.ui.ViewNameHierarchyNode, arg13: io.opentelemetry.context.Context, arg14: com.linkedin.sdui.data.TrackingTransformer, arg15: kotlin.jvm.functions.Function1, arg16: kotlin.jvm.functions.Function1, arg17: int, arg18: int, arg19: kotlin.jvm.functions.Function2, arg20: int |  |
| [makeStreamingNetworkCall](#9a05cf6dd3d33818) | arg0: java.lang.String, arg1: java.lang.String, arg2: com.google.protobuf.GeneratedMessageLite, arg3: java.lang.String, arg4: java.lang.String, arg5: kotlin.jvm.functions.Function0, arg6: proto.sdui.common.RequestMetadata, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: kotlin.jvm.functions.Function1 |  |
| [primaryThenActionsStream$default](#0096c815b00ee10e) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.liauthlib.sso.LiSSOHelper$1, arg4: kotlin.jvm.functions.Function0, arg5: kotlin.jvm.functions.Function1, arg6: kotlin.jvm.functions.Function1, arg7: kotlin.jvm.functions.Function1, arg8: kotlin.jvm.functions.Function1, arg9: kotlin.jvm.functions.Function1, arg10: kotlin.jvm.functions.Function2, arg11: kotlin.jvm.functions.Function2, arg12: kotlin.jvm.functions.Function2, arg13: java.lang.String, arg14: int |  |
| [processStates](#6523cba69f2489c1) | arg0: java.util.List, arg1: java.lang.String, arg2: com.linkedin.android.infra.sdui.CloseableRegistry |  |
| [setupTracerRequestExtras](#96e0179fcd8f0447) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.google.protobuf.GeneratedMessageLite, arg2: java.lang.String |  |
| [<clinit>](#828fd9d9494081c4) |  |  |
| [onEnd$default](#4c310909202f1d1c) | arg0: com.linkedin.android.infra.sdui.repo.SduiRepositoryPerfListenerImpl, arg1: com.linkedin.android.infra.sdui.pem.SduiNetworkRequestKey, arg2: int, arg3: java.lang.String, arg4: java.util.Map, arg5: boolean, arg6: java.io.IOException, arg7: long, arg8: java.lang.String, arg9: java.lang.String, arg10: int |  |
| [onNetworkMetricsTimeout](#4d9d71b59e5d7f16) | arg0: io.opentelemetry.api.trace.Span |  |
| [onStart](#9da959f6fe00f021) | arg0: com.linkedin.android.infra.sdui.pem.SduiNetworkRequestKey, arg1: com.google.protobuf.GeneratedMessageLite, arg2: com.linkedin.android.semaphore.util.NetworkManagerUtil$1, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: io.opentelemetry.context.Context |  |
| [<clinit>](#7afd478501e9d67c) |  |  |
| [<clinit>](#d99d8c1a840e3000) |  |  |
| [<clinit>](#5eaf5f133b9fe90c) |  |  |
| [writeStateUpdateBatchToCache](#a7e786aa18d55db5) | arg0: java.util.List, arg1: kotlin.jvm.functions.Function1 |  |
| [dedupeStateUpdatesByCacheKey](#3b15d38e2f8a8ed1) | arg0: java.util.List |  |
| [create](#df5c1643c6eab124) | arg0: java.lang.Object, arg1: kotlin.coroutines.Continuation |  |
| [invoke](#bff9ed6621d5d74d) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invokeSuspend](#1bbb9eb1227219f3) | arg0: java.lang.Object |  |
| [<clinit>](#28f1a69fd99d1e08) |  |  |
| [readRawTemplates](#4948b2fdd24caf4d) | arg0: java.util.Set |  |
| [writeBatchAndAwait](#21baaaec33afc21d) | arg0: java.util.List, arg1: java.util.Collection, arg2: kotlin.coroutines.jvm.internal.SuspendLambda |  |
| [invokeSuspend](#abff02ccbb252d28) | arg0: java.lang.Object |  |
| [dispatchUnsatisfiedActions](#4af6b3e7c3bac618) | arg0: kotlinx.coroutines.flow.FlowKt__ShareKt$launchSharing$1, arg1: com.linkedin.android.infra.presenter.LiveDataFollower$inputs$2, arg2: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [addCollectionListener](#bd2b7006f25f2c74) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: com.linkedin.sdui.transformer.state.CollectionStateListener, arg2: com.linkedin.android.infra.sdui.CloseableRegistry |  |
| [clearCollection](#cbe6f3cd8f66776e) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: boolean, arg2: io.opentelemetry.context.Context |  |
| [initializeCollection](#95ef7f9a200548c4) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.util.ArrayList, arg2: proto.sdui.components.core.PagingComponentList, arg3: boolean, arg4: boolean, arg5: io.opentelemetry.context.Context, arg6: java.lang.String, arg7: proto.frontendinfra.ResponseContext |  |
| [registerNamespace](#4825ac213d614c12) | arg0: com.linkedin.android.infra.sdui.state.StateKey |  |
| [removeItemFromAllCollections](#4246b47b02abeaae) | arg0: java.lang.String, arg1: io.opentelemetry.context.Context |  |
| [removeItemFromCollection](#dd724c2003f6b7c1) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: java.lang.String, arg2: com.linkedin.sdui.transformer.state.DeleteDirection, arg3: io.opentelemetry.context.Context |  |
| [removeItemFromNamespace](#334cb5657d47f7f7) | arg0: java.lang.String, arg1: java.lang.String, arg2: boolean, arg3: io.opentelemetry.context.Context |  |
| [addCollectionListener](#60fd0b2370e1b2d5) | arg0: com.linkedin.android.infra.sdui.state.StateKey, arg1: com.linkedin.sdui.transformer.state.CollectionStateListener, arg2: com.linkedin.android.infra.sdui.CloseableRegistry |  |
| [deleteStates](#860d59c1c3b0afdd) | arg0: java.util.Set |  |
| [persistStatesBatch](#f3860f0bdc03d55e) | arg0: java.util.Set, arg1: kotlin.jvm.functions.Function1 |  |
| [validateAndPreloadStates](#8103dcf20800d9c4) | arg0: java.util.Set |  |
| [invoke](#765af3ea2220c2ad) | arg0: java.lang.Object |  |
| [getStateUpdateFromCache](#36284978bbddf5ef) | arg0: com.linkedin.android.infra.sdui.state.StateKey |  |
| [resolveStateUpdatesForPersist$infra_sdui_viewmodel](#5631771bbb4b4225) | arg0: java.util.Set |  |
| [onAttach$default](#959fb6135f34f043) | arg0: com.linkedin.android.infra.sdui.tracking.FragmentPageTracker, arg1: androidx.fragment.app.Fragment, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: int |  |
| [invoke](#c123030c0392ea0b) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [invoke](#93d33c0a5e68d014) |  |  |
| [invoke](#2c9adcbab6f4f487) | arg0: java.lang.Object, arg1: java.lang.Object |  |
| [activateScroller](#2cbfd7cbd78d7020) | arg0: androidx.compose.foundation.lazy.LazyListState, arg1: kotlinx.coroutines.CoroutineScope |  |
| [invokeSuspend](#bd50dd76d7a86f57) | arg0: java.lang.Object |  |
| [<clinit>](#13efc5dd0e5407f5) |  |  |
| [getWebLinks](#5c5e54459c163eaa) | arg0: java.lang.String |  |
| [invoke](#bea65123349d13c4) | arg0: java.lang.Object |  |
| [invokeSuspend](#6caa16a1786cd3f7) | arg0: java.lang.Object |  |
| [invokeSuspend](#ffcd4099d1004412) | arg0: java.lang.Object |  |
| [invokeSuspend](#afaf8c016c61d088) | arg0: java.lang.Object |  |
| [onRefresh](#2c8ace90db2547a6) |  |  |
| [fetchNavigationToNestedDestination](#5d85c95fcfa1c661) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.util.List, arg3: java.lang.String, arg4: com.google.protobuf.Struct, arg5: java.util.List, arg6: java.lang.Boolean |  |
| [fetchScreenDestinationContent](#8cc417ef3ff1b51f) | arg0: java.util.ArrayList, arg1: java.lang.String, arg2: com.google.protobuf.Struct, arg3: java.util.List, arg4: proto.sdui.common.RequestMetadata |  |
| [getAction](#500a00a266252ebd) | arg0: proto.sdui.actions.core.ServerRequest, arg1: boolean, arg2: proto.sdui.common.RequestMetadata, arg3: com.linkedin.android.litrackingcompose.ui.ViewNameHierarchyNode, arg4: java.lang.String, arg5: java.lang.String, arg6: java.lang.String, arg7: java.util.Map |  |
| [handleRealtimeConnectAction](#992154511ca83911) | arg0: com.linkedin.android.architecture.data.Resource, arg1: proto.frontendinfra.ResponseContext |  |
| [onClick](#390844cad31679b1) | arg0: android.content.DialogInterface, arg1: int |  |
| [onClick](#a27c98099038405f) | arg0: android.view.View |  |
| [<init>](#d0cf201f2e244e50) | arg0: com.linkedin.android.hiring.JobPostingRepository, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#f40b8781ad6779e1) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: com.linkedin.android.infra.lix.LixHelper, arg3: java.util.Map, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: java.lang.String, arg6: java.lang.String, arg7: com.linkedin.android.pem.PemTracker, arg8: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#5010a8454c86b7e5) | arg0: com.linkedin.android.mynetwork.invitations.InvitationActionsRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.relationships.invitation.GenericInviterUnionForWrite, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.lang.String, arg4: org.json.JSONObject, arg5: androidx.collection.ArrayMap, arg6: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: com.linkedin.android.infra.data.FlagshipDataManager, arg9: java.lang.String |  |
| [<init>](#ad9b0e408b0ed540) | arg0: com.linkedin.android.premium.uam.redeem.AtlasRedeemRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String, arg6: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.TrackingContextForInput, arg7: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#4bc3f078152be880) | arg0: com.linkedin.android.sharing.framework.WritingAssistantRepositoryImpl, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.text.TextViewModelForInput, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.RefineMode, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#bed496db56f5218f) | arg0: com.linkedin.android.trust.reporting.ReportingFormPageRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: java.util.ArrayList, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.semaphore.ContentSource, arg6: com.linkedin.android.pegasus.gen.common.Urn, arg7: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#d7e7d68cd3ed7730) |  | GROWTH_DASH_INVITATIONS, voyagerContentcreationDashWritingAssistant.64e866d0433e1bcce86a1f764ef1b85f, voyagerPremiumDashPremiumRedeemFlow.846d59fe43390c7348c76cee3fd0142d, voyagerTrustDashContentReportingForm.8be2393b9814098acb70d8111fa219ff |
| [buildLegoRoute](#d125f49de0cb1733) | arg0: java.lang.String, arg1: java.lang.String | GROWTH_PAGE_CONTENT_DASH |
| [fetchLegoPageContent](#e28df8d99f293126) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: androidx.collection.ArrayMap, arg4: java.lang.String |  |
| [onTrackImpression](#1798275c9e00320c) | arg0: com.linkedin.android.litrackinglib.viewport.ImpressionData, arg1: android.view.View, arg2: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder | LEGO_DASH_WIDGET_IMPRESSION |
| [sendActionEvent$1](#a37a0d9d3f25e56c) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.segments.lego.ActionCategory, arg2: boolean | LEGO_DASH_WIDGET_ACTION |
| [sendActionEvent](#3c6343cc785d96e3) | arg0: java.lang.String | LEGO_DASH_WIDGET_ACTION |
| [sendLegoTrackingEvent](#1321509730ee1a10) | arg0: com.linkedin.android.infra.shared.Routes, arg1: com.linkedin.data.lite.RecordTemplate |  |
| [sendWidgetImpressionEvent](#675b4286c747faf7) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.segments.lego.WidgetVisibility, arg2: boolean | LEGO_DASH_WIDGET_IMPRESSION |
| [<init>](#367ffef2334feef1) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: com.linkedin.android.segment.ChameleonRepository, arg2: androidx.work.WorkManager, arg3: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg4: java.lang.String | voyagerSegmentsDashChameleonSegment.1de526acedae678b11009938016399df |
| [invokeFlow](#1b16d3f923205525) | arg0: androidx.fragment.app.FragmentManager, arg1: com.linkedin.android.semaphore.api.ResponseListener, arg2: java.lang.String, arg3: com.linkedin.security.android.ContentSource, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [invokeFlowInternal](#4f2eb350c6724f34) | arg0: androidx.fragment.app.FragmentManager, arg1: com.linkedin.android.semaphore.api.ResponseListener, arg2: com.linkedin.security.android.ContentSource, arg3: java.lang.String, arg4: com.linkedin.android.infra.ui.GridImageLayoutEntityConfig, arg5: java.lang.String, arg6: java.lang.String, arg7: java.lang.String, arg8: int, arg9: com.linkedin.android.tracking.v2.event.PageInstance, arg10: boolean, arg11: java.lang.String |  |
| [getRequest](#82c9939ab8d25033) | arg0: java.lang.String |  |
| [<init>](#3606e3b707e829bb) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pegasus.gen.common.JsonModel |  |
| [<init>](#3c4010c9769ce734) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.gen.common.JsonModel, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#ee9fb74b612b8e74) |  | MY_NETWORK_CONNECT_DASH, SETTINGS_DASH |
| [update](#a117424294748392) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.MySettings, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.MySettings, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [writeToCache](#89f413f76a3dab40) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.MySettings |  |
| [submit](#d0c9c277f6ef806d) | arg0: android.app.Activity, arg1: com.linkedin.android.shaky.Result |  |
| [invoke](#72c7143dffc9d4ab) | arg0: java.lang.Object |  |
| [onClick](#689fa8d2aaba5e0d) | arg0: android.content.DialogInterface, arg1: int |  |
| [onClick](#049d8a124c65c9a8) | arg0: android.view.View |  |
| [saveImageToMediaStore](#f95863682188da19) | arg0: android.content.Context |  |
| [getLearningPlayStoreUrl](#f529cc9139edfc80) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String |  |
| [onResponse](#d073b8aadb2072db) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [run](#417df22d60ba1bd8) |  |  |
| [safeModelUpdated](#908812ad802a8527) | arg0: com.linkedin.data.lite.DataTemplate | ME |
| [loadMeFromNetwork](#7b549612d0269dde) |  | voyagerIdentityDashProfiles.7186fe864099dc0343c4b65e736363e9 |
| [loadMySettings](#8c7c3bd15234cd24) |  |  |
| [getIdFromListHeader](#343b5359fd7bbc7b) | arg0: java.util.Map |  |
| [$values](#f0855cca779bda6d) |  | AD_CHOICE, AMBRY_UPLOAD_URLS, APP_ACTIVATION_ENCRYPTION, ASSESSMENTS_BY_CATEGORY, BASIC_LOCATION, BIRTHDAY_SPLASH, CANDIDATE_INTEREST_MEMBER, CAREER_EXPERTS_RATE_AND_REVIEW_FORM_RESPONSE, CHAMELEON_CONFIG, CHAMELEON_SEGMENTS, CHECKPOINT_CHALLENGESV3, CHECKPOINT_SESSION_UPGRADE, COMPANY, COMPANY_CAREER_PAGE_SETTINGS, COMPANY_DASH, COMPANY_DASH_LANDING_PAGE, COMPANY_DECO, COMPANY_RECOMMENDATIONS, COMPANY_TARGETED_CONTENT, COMPANY_VIEW, COMPANY_WORKPLACE_POLICY, CONNECTIONS_DASH, CONNECTIONS_SUMMARY, CONTENT_CREATION, CONTENT_CREATION_CONTAINERS, CONTENT_CREATION_DASH, CONTENT_CREATION_DASH_CONTAINERS, CONTENT_CREATION_DASH_EXTERNAL_URL_PREVIEW, CONTENT_CREATION_DASH_GUIDER_PROMPTS, CONTENT_CREATION_DASH_TRANSACTIONAL_ACTIONS, CONTENT_CREATION_MEDIA_ASSET_STATUS_V2, CONTENT_CREATION_SHAREBOX_INITIATION, COUNTRY, DASHBOARD, DASH_JOB_APPLICATIONS, DASH_JOB_APPLICATION_MANAGEMENT_SETTINGS, DASH_JOB_EMPLOYMENT_STATUSES, DASH_JOB_OPEN_TO_HIRING_SHOW_CASE, DASH_JOB_POSTING_FLOW_ELIGIBILITY, DASH_JOB_WORKPLACE_TYPE, DASH_MEDIA_TRANSCRIPTS, DASH_NEWS_RUNDOWN, DASH_NEWS_STORYLINES, DASH_TOP_CARD_LIVE_VIDEO, DASH_UNDERAGE_CHECK, DASH_VIDEO_PLAY_META_DATA, DISCOVER_LANDING_STORY, EMAIL, FEED, FEED_ATTACHMENTS, FEED_COMMENTS, FEED_CONTENT_TOPIC_DATA, FEED_DASH_COMMENT_SUPPLEMENT, FEED_DASH_DYNAMIC_POLL_VOTES, FEED_DASH_FEEDBACK_FORM, FEED_DASH_LEAD_GEN_FORM, FEED_DASH_MINI_UPDATES, FEED_DASH_NAV_UPSELLS, FEED_DASH_SAVE_STATES, FEED_FEATURE_ACTION, FEED_FOLLOWING_STATES_DASH, FEED_HIDE_POST, FEED_HITS, FEED_IDENTITY_MODULE, FEED_INTEREST_UPDATES_V2, FEED_LEAD_GEN_FORM, FEED_NORMCOMMENTS, FEED_PACKAGE_RECOMMENDATIONS, FEED_POLL, FEED_POLL_SUMMARY, FEED_POLL_VOTE_DASH, FEED_REPOSTS, FEED_RICH_RECOMMENDATIONS, FEED_SAVED_ITEMS, FEED_SAVED_ITEMS_FILTERS, FEED_SAVE_STATES_DASH, FEED_SHARES, FEED_SOCIAL, FEED_SOCIAL_DASH_NORM_COMMENTS, FEED_SOCIAL_DASH_SOCIAL_DETAILS, FEED_TAGGED_ENTITIES, FEED_TOPICS, FEED_TRANSLATION, FEED_UPDATES_V2, FEED_UPDATES_V2_ACTIONS, FEED_UPDATES_V2_DEBUG, FEED_UPDATE_ACTIONS, FEED_URL_PREVIEW, FILE_UPLOAD_TOKEN, FLAVORED_JOB_RECOMMENDATIONS, GEO, GLOBAL_ALERTS, GLOBAL_ALERTS_ACTION, GOALS_DASH, GRAPHQL, GROUPS_ADMIN_SETTINGS, GROUPS_DASH, GROUPS_DASH_GROUP_PROMOTIONS, GROUPS_DASH_MEMBERSHIPS, GROUPS_DASH_POST_PINS, GROUPS_RECOMMENDATIONS, GROUPS_UPDATES_V2, GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTIONS, GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTION_STATUS, GROWTH_DASH_COMMUNITY_INVITER_STATISTICS, GROWTH_DASH_INVITATIONS, GROWTH_ONBOARDING_HANDLES_DASH, GROWTH_ONBOARDING_ONBOARDING_INSIGHTS_DASH, GROWTH_PAGE_CONTENT_DASH, GUIDED_EDIT_FLOWS, GUIDED_EDIT_STANDARDIZATION, HIRING_APPLICATIONS, HIRING_DASH_JOB_POSTING_NEXT_BEST_ACTION, HIRING_DASH_ONLINE_JOB_FULFILLMENTS, HIRING_DASH_ORGANIZATION_EMAIL_VERIFICATION, HIRING_DASH_ORGANIZATION_MEMBER_VERIFICATION, HIRING_INVITE_HIRING_PARTNERS, HIRING_JOB_POSTING_PREFILL, HIRING_OPEN_TO_PHOTO_FRAME_RESPONSE, HIRING_ORGANIZATION_MEMBER_VERIFICATIONS, HIRING_TEAM_LIST, IDENTITY_NORMALIZED_PROFILES, IDENTITY_PROFILES, IDENTITY_PROFILE_ACTIONS_V2, IDENTITY_PROFILE_UPDATES_V2, INLAY, JOB, JOBS_ASSESSMENT_CANDIDATE_QUALIFICATION_FORM, JOBS_BADGING, JOBS_COLLECTION_SUBSCRIPTIONS, JOBS_DASH_AMBRY_UPLOAD_URLS, JOBS_DASH_JOB_POSTING, JOBS_DASH_JOB_SEEKER_PREFERENCES, JOBS_DASH_ONSITE_APPLY_APPLICATION, JOBS_DASH_POST_APPLY_PROMO, JOBS_DASH_POST_APPLY_PSQ_SUBMISSION, JOBS_DASH_SHARE_PROFILE_WITH_POSTER, JOBS_EASY_APPLY_FORMS, JOBS_HOME_FEED, JOBS_HOME_TEMPLATES, JOBS_JOB_ALERTS, JOBS_JOB_POSTINGS, JOBS_POST_APPLY_PROMO, JOBS_SEARCH_HITS_DASH, JOBS_SUPERTITLE, JOBS_WORKPLACE_TYPE, JOB_ACTIVITIES, JOB_ACTIVITY_CARDS, JOB_ALERT_CREATE_ELIGIBILITIES, JOB_APPLICANT_INSIGHTS, JOB_APPLICATIONS, JOB_APPLICATIONS_RATING_BULK, JOB_BUDGETS, JOB_BUDGET_FORECAST, JOB_BUDGET_RECOMMENDATIONS, JOB_DASH_CANDIDATE_REJECTION_RECORD, JOB_EMPLOYMENT_STATUSES, JOB_HIRING_REJECTION_RECORD, JOB_MEMBER_RESUME, JOB_POSTINGS, JOB_POSTING_CREATE_ELIGIBILITY, JOB_POSTING_FLOW_ELIGIBILITY, JOB_POSTING_REFERRALS, JOB_PUBLIC_TRANSIT, JOB_RECOMMENDATIONS, JOB_RELEVANCE_FEEDBACK, JOB_RELEVANCE_FEEDBACK_DASH, JOB_SALARY_INFO, JOB_SALARY_INSIGHTS, JOB_SEARCH, JOB_SEEKER_PREFERENCES, JOB_SEEKER_SAVED_ANSWERS, JOB_SEMANTIC_SEARCH, JYMBII, LANGUAGE_SELECTION, LAUNCHPAD_CARD_V2, LAUNCH_ALERT, LEARNING_COURSES, LEARNING_PATHS, LEARNING_REVIEWS, LEGO_DASH_PAGE_IMPRESSION, LEGO_DASH_WIDGET_ACTION, LEGO_DASH_WIDGET_IMPRESSION, LIVE_VIDEO_COMMENT_MUTE_TOGGLE, LIVE_VIDEO_UPDATES, LIX, LOCAL_SKILL_EXPERT_SUGGESTIONS, MARKETING_SOLUTIONS_PROMOTION_TEMPLATE, MARKETPLACES_DASH_GENERIC_REQUESTS_FOR_PROPOSALS, MARKETPLACES_DASH_REVIEW_INVITATION_FORM, MARKETPLACES_ENGAGEMENT, MARKETPLACES_MARKETPLACE_REVIEWS, MARKETPLACES_PROJECT_DETAILS, MARKETPLACES_PROJECT_MESSAGE_CARDS, MARKETPLACES_PROJECT_PROPOSALS, MARKETPLACES_PROPOSAL_SUBMISSION_FORM, MARKETPLACES_REVIEW_INVITATION_CARDS, MARKETPLACES_SERVICES_MEDIA_SECTIONS, MARKETPLACES_SERVICES_PAGES_FORM, MARKETPLACES_SERVICE_QUESTIONNAIRE, ME, MEDIA_ASSETS, MEDIA_ASSETS_SCAN_STATUS_DASH, MEDIA_ASSET_STATUS, MEDIA_ASSET_STATUS_DASH, MEDIA_ASSET_STATUS_V2, MEDIA_OVERLAY, MEDIA_UPLOAD_METADATA, MEDIA_UPLOAD_METADATA_DASH, MEMBER_EMAIL_ADDRESS, MESSAGING_CONVERSATIONS, MESSAGING_CONVERSATION_ACCESS_CODE_PREVIEWS, MESSAGING_DASH_AWAY_STATUS, MESSAGING_DASH_BADGING, MESSAGING_DASH_NUDGE, MESSAGING_DASH_SALE_MESSAGING, MESSAGING_DASH_SECONDARY_INBOX, MESSAGING_DASH_SPONSORED_MESSAGING, MESSAGING_DASH_THIRD_PARTY_MEDIA, MESSAGING_PRESENCE_STATUSES, MESSAGING_SETTINGS, MESSAGING_THIRD_PARTY_MEDIA, MESSAGING_VIDEO_MEETING, MESSAGING_VIDEO_MEETING_PROVIDER_AUTH_INFO, ME_FEED_CARDS, ME_FEED_HEADER, ME_WVMP_CARDS, MINIPROFILE, MULTI_PHOTO_CREATE, MUPLD, MUPLD_ATTACHMENT, MUPLD_JOB_APPLICATION_RESUME, MUX, MY_NETWORK_CONNECTIONS, MY_NETWORK_CONNECTION_INSIGHTS, MY_NETWORK_CONNECT_DASH, MY_NETWORK_START_DATE_PROMO, NEW_TO_VOYAGER, NEXT, NOTIFICATIONS_DASH_BADGING_ITEM_COUNTS, NOTIFICATION_BADGING, NOTIFICATION_CARDS_DASH, NOTIFICATION_EDGE_SETTING, NOTIFICATION_SETTINGS_DASH, ONBOARDING_FIRSTLINE, ONBOARDING_STEP_DASH, ONBOARDING_STEP_FLOW, OPEN_TO_AUDIENCE_BUILDER_FORM, OPEN_TO_WORK_FORM_ELEMENT_INPUT, ORGANIZATION_ADMINISTRATORS_DASH, ORGANIZATION_COMPANIES, ORGANIZATION_DASH_ORGANIZATIONAL_PAGE_FOLLOW, ORGANIZATION_DASH_SUGGESTIONS, ORGANIZATION_FEATURED_CONTENT_CAROUSELS, ORGANIZATION_JOBS, ORGANIZATION_PRODUCT_MARKETPLACE_REVIEW_FORM, ORGANIZATION_PRODUCT_MICRO_SURVEY, ORGANIZATION_SCHOOL_V2, PAGES_MESSAGING_INBOX_UPDATE, PAGES_RESTRICTION_DELETE, PARTICIPATE_REACTIONS_DASH, PREMIUM_CANCELLATION_FLOW, PREMIUM_CANCELLATION_SURVEY, PREMIUM_CANCELLATION_WINBACK, PREMIUM_CHOOSERFLOW, PREMIUM_COMPANY_INSIGHTS_CARD, PREMIUM_DASH_ANALYTICS_CARD, PREMIUM_DASH_ANALYTICS_EXPORT, PREMIUM_DASH_ANALYTICS_OBJECT, PREMIUM_DASH_GIFTING_COUPON_DATA, PREMIUM_DASH_INTERVIEW_LEARNING_CONTENT, PREMIUM_DASH_INTERVIEW_PREP_WELCOME_MODAL, PREMIUM_DASH_INTERVIEW_REVIEWER_RECOMMENDATIONS, PREMIUM_DASH_QUESTIONS, PREMIUM_DASH_QUESTION_RESPONSES, PREMIUM_DASH_SUBSCRIPTION_CHECKOUT, PREMIUM_DASH_WELCOME_FLOW_CARDS, PREMIUM_INSIGHTS, PREMIUM_INTERVIEW_CATEGORIES, PREMIUM_JOB_APPLICANT_INSIGHTS_DASH, PREMIUM_LEARNING, PREMIUM_NOTIFICATION_SETTING_GROUPS, PREMIUM_PROFINDER_GENERIC_REQUESTS_FOR_PROPOSALS, PREMIUM_PROFINDER_PROMO, PREMIUM_PROFINDER_QUESTIONNAIRE, PREMIUM_PROFINDER_RELATEDSERVICES, PREMIUM_PROFINDER_REQUEST_FOR_PROPOSALS, PREMIUM_PROFINDER_SERVICE_CATEGORIES, PREMIUM_PURCHASE_INTENTS_SURVEY, PREMIUM_QUESTIONS, PREMIUM_QUESTION_RESPONSES, PREMIUM_REDEEM_FLOW, PREMIUM_REFERRALS_FLOW, PREMIUM_SURVEY, PREMIUM_SURVEY_FLOW, PREMIUM_UPSELL, PRIVACY_SETTINGS, PROFESSIONAL_EVENTS_DASH, PROFESSIONAL_EVENTS_V2, PROFESSIONAL_EVENT_DASH_MANAGE_PARTICIPANTS, PROFESSIONAL_EVENT_DASH_ORGANIZERS, PROFILE, PROFILE_COMPLETION_METER, PROFILE_DASH, PROFILE_DASH_EDUCATIONS, PROFILE_DASH_EMPLOYMENT_TYPES, PROFILE_DASH_GEO, PROFILE_DASH_NEXT_BEST_ACTION, PROFILE_DASH_PHOTO_FRAMES, PROFILE_DASH_POSITIONS, PROFILE_DASH_PROFILE_CARDS, PROFILE_DASH_PROFILE_COMPONENTS, PROFILE_DASH_PROFILE_FEATURED_ITEM_CARDS, PROFILE_DASH_PROFILE_PAGED_LIST_COMPONENTS, PROFILE_DASH_RECOMMENDATIONS, PROFILE_DASH_RECOMMENDATION_REQUEST, PROFILE_DASH_SELF_IDENTIFICATION, PROFILE_DASH_SELF_IDENTIFICATION_SWITCH_CONTROLS, PROFILE_DASH_SKILLS, PROFILE_DASH_TREASURY_MEDIA, PROFILE_ENDORSEMENTS, PROFILE_IN_APP_EDUCATION, PROFILE_SKILL_INSIGHT, PROPS_APPRECIATION_CREATE, PROPS_APPRECIATION_TEMPLATE, PROPS_HOME_CARDS, PSETTINGS_GROUP, PUBLISHING_CONTENT, PUBLISHING_CONTENT_SERIES, PUBLISHING_CONTENT_SERIES_UPDATES_V2, PUBLISHING_CONTRIBUTING_STATE_ACTION, PUBLISHING_DASH_CONTENT_SERIES, PUBLISHING_DASH_SERIES_SUBSCRIBERS, PUBLISHING_SUBSCRIBE_ACTION, PUSH_REGISTRATION, RATE_THE_APP_FEEDBACK, RECENT_JOB_SEARCHES, RECENT_JOB_SEARCHES_DASH, RECOMMENDED_ASSESSMENTS, RELATIONSHIPS_COHORTS, RELATIONSHIPS_DASH_COHORTS, RELATIONSHIPS_DASH_DISCOVERY, RELATIONSHIPS_DASH_INVITATIONS_SUMMARY, RELATIONSHIPS_DASH_INVITATION_ACCEPTANCE_NOTIFICATION_CARDS, RELATIONSHIPS_DISCOVERY, RELATIONSHIPS_INVITATION_VIEWS, RELATIONSHIPS_MYNETWORK_NOTIFICATIONS, RELATIONSHIPS_PEOPLE_YOU_MAY_KNOW, SAME_NAME_DIRECTORY, SAVE_PROSPECT_IN_SMALL_BUSINESS, SCALABLE_NAV, SCHEDULED_CONTENT_DASH_VIEWER_STATE, SCHEDULE_POST_DETAIL, SCHEDULE_POST_SHARE_PREVIEWS, SCREENING_QUESTION_RECOMMENDATIONS, SCREENING_QUESTION_SETTINGS, SCREENING_QUESTION_TALENT_QUESTION, SCREENING_QUESTION_TEMPLATE, SCREENING_QUESTION_TEMPLATE_PARAMETER_TYPEAHEAD, SEARCH_APPEARANCES, SEARCH_DASH_ALERT, SEARCH_DASH_HISTORY, SEARCH_DASH_HOME, SECURE_MUX, SETTINGS_DASH, SKILL_ASSESSMENT_ATTEMPT_REPORTS, SKILL_ASSESSMENT_QUESTION, SKILL_ASSESSMENT_RECOMMENDED_JOBS_INFINITE, SKILL_ASSESSMENT_SHAREABLE_ENTITIES, SKILL_DEMONSTRATION_SUBMIT_RESPONSE, SKILL_MATCH_SEEKER_INSIGHT, STATE, SUGGESTED_ENDORSEMENT, SUGGESTED_POSTS, SUGGESTED_ROUTES, TREASURY_URL_PREVIEW, TRUST_DASH_CONTENT_REPORTING_FORM, VERIFY_PASSWORD_STRENGTH, VIDEO_ASSESSMENT, VIDEO_ASSESSMENT_DASH, VIDEO_ASSESSMENT_SUBMIT, VIDEO_ASSESSMENT_SUBMIT_DASH, VIDEO_INTRO_INVITE, VIDEO_INTRO_QUESTIONS, VIDEO_INTRO_QUESTIONS_DASH, VIDEO_STORIES, WRITING_ASSISTANT_GENERATE_TEXT |
| [<clinit>](#862d879097791a33) |  |  |
| [buildRouteForId](#c5b95c0840c659ed) | arg0: java.lang.String |  |
| [buildUponRoot](#9170f997c3cddf5a) |  |  |
| [values](#e0cf0a4a61282319) |  |  |
| [<clinit>](#96de3a02549179f2) |  |  |
| [addHttpPrefixIfNecessary](#3402551af8bf2391) | arg0: java.lang.String |  |
| [fetchUpdates](#328eb9dc81047399) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentCollectionsContentType, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.architecture.clearable.ClearableRegistry |  |
| [onError](#9d57fd78fcef9d47) | arg0: java.io.IOException |  |
| [onFailure](#fca718630d423155) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map, arg3: java.io.IOException |  |
| [onFailure](#7b6c4da664636580) | arg0: int, arg1: byte[], arg2: java.util.Map, arg3: java.io.IOException |  |
| [onSuccess](#a93067c1f3ac596d) | arg0: int, arg1: java.lang.Object, arg2: java.util.Map |  |
| [parseErrorResponse](#f4adc3669ff8e8ea) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [parseSuccessResponse](#4e8b65fc55a9b3f2) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [newIntent](#b073d7055821150a) | arg0: android.content.Context, arg1: com.linkedin.android.infra.BundleBuilder |  |
| [<clinit>](#08c3a5613205f8a1) |  |  |
| [<clinit>](#b77d1dd0daeab016) |  |  |
| [getDataBinder](#9afc16b12dba4e9e) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#3fba8726f05c3c3b) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |
| [<clinit>](#309f47e659672d41) |  |  |
| [getDataBinder](#78431813a7c5779b) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [onActive](#80efb589932e7fe0) |  |  |
| [$r8$lambda$KqmguNNTF0eUWLAES08IOSlc5GM](#d3e0923b2532e87c) | arg0: com.linkedin.android.infra.viewmodel.CachedStateHandle |  |
| [onRequestComplete](#4feef123648119c4) | arg0: java.util.Map, arg1: com.linkedin.android.datamanager.DataManagerException, arg2: int |  |
| [intercept](#191a29db640d8da3) | arg0: com.linkedin.android.webrouter.core.CurrentActivityGetter, arg1: com.linkedin.android.webrouter.core.Request |  |
| [launchWebViewer](#966fe2ebf777eaba) | arg0: com.linkedin.android.sharing.ShareBundleBuilder, arg1: boolean |  |
| [<clinit>](#b8cfa67cff8b54ba) |  |  |
| [composeMail](#55e5c43a0f9d092a) | arg0: android.app.Activity, arg1: java.lang.String[], arg2: java.lang.String, arg3: java.lang.String |  |
| [openInExternalBrowser](#16e2e7ca0a86b756) | arg0: android.app.Activity, arg1: java.lang.String |  |

<a id="4802d97fea999939"></a>

## onChanged

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/CachedModelStoreImpl$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/hiring/dashboard/JobOwnerViewTopCardFeature;`, `Lcom/linkedin/android/hiring/dashboard/JobOwnerViewTopCardViewData;`, `Lcom/linkedin/android/hiring/jobcreate/JobPostingSubmitFeature$JobPostingWrapper;`, `Lcom/linkedin/android/hiring/opento/HiringPartnersRecipientEntryFeature$RecipientEntryDataHolder;`, `Lcom/linkedin/android/media/ingester/job/IngestionTask;`, `Lcom/linkedin/android/media/pages/mediaviewer/themes/MediaViewerThemePillViewData;`, `Lcom/linkedin/android/media/pages/mediaviewer/themes/MediaViewerThemeScrollData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/Geo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingCompanyEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingCompanyUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingCreateEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingCreateEligibilityUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingFlowEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OpenToHiringJobShowcase;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobCompanyUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingCompany;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/MediaSource;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/voyager/jobs/JobPosting;`, `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/ask/PMJ`.

<a id="2f4ab0b78741f139"></a>

## delete

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/CachedModelStoreImpl;->delete(Lcom/linkedin/android/infra/CachedModelKey;)V
```


<a id="b2d676c87f9e1816"></a>

## get

DEX: `classes4.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/infra/CachedModelStoreImpl;->get(Lcom/linkedin/android/infra/CachedModelKey;Lcom/linkedin/data/lite/DataTemplateBuilder;)Landroidx/lifecycle/MutableLiveData;
```


<a id="7159ebaf1c4fa737"></a>

## put

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.CachedModelKey`.

```text
Lcom/linkedin/android/infra/CachedModelStoreImpl;->put(Lcom/linkedin/data/lite/RecordTemplate;)Lcom/linkedin/android/infra/CachedModelKey;
```


<a id="4d81937fd47f423d"></a>

## getCommenter

DEX: `classes3.dex`. Return: `com.linkedin.android.pegasus.dash.gen.voyager.dash.social.Commenter`.

```text
Lcom/linkedin/android/infra/acting/DashMemberActingEntity;->getCommenter(Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/pegasus/gen/common/Urn;)Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Commenter;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/CommentActor$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/social/Commenter$Builder;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/in/`.

<a id="a2f47b25bae93cc2"></a>

## getAppStoreLink

DEX: `classes6.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/infra/app/AppInfo;->getAppStoreLink(Ljava/lang/String;Ljava/lang/String;)Landroid/net/Uri;
```

Path/URL literals (presence does not prove endpoint use): `https://play.google.com/store/apps/details?id=`.

<a id="199c0f4edf883f8b"></a>

## parseSuccessResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/app/BaseActivity$2;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="dc90c53cbcf37c94"></a>

## onKeyUp

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/app/BaseActivity;->onKeyUp(ILandroid/view/KeyEvent;)Z
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lproto/sdui/actions/core/PresentationStyle;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/mypreferences/m/categories/account`, `https://www.linkedin.com/help/linkedin/?trk=p_settings_helpcenter_globalnav_android`.

<a id="608f06aeb939a49d"></a>

## onFragmentResumed

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/app/DmaFragmentCallbacks;->onFragmentResumed(Landroidx/fragment/app/FragmentManager;Landroidx/fragment/app/Fragment;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadView;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="0b4c8d6ecb024b7f"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/app/PermissionRequester$5;->onClick(Landroid/content/DialogInterface;I)V
```


<a id="28117c29e1ebd3af"></a>

## navigateTo2FAChallenge

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/app/Push2FANotificationActivityListenerImpl;->navigateTo2FAChallenge(Ljava/lang/String;)V
```


<a id="7f4eb9bcc56eb45f"></a>

## createAppShortcutInfo

DEX: `classes4.dex`. Return: `android.content.pm.ShortcutInfo`.

```text
Lcom/linkedin/android/infra/app/ShortcutHelper;->createAppShortcutInfo(Landroid/content/Context;Lcom/linkedin/android/home/HomeIntent;Lcom/linkedin/android/home/HomeBundle;Lcom/linkedin/android/deeplink/routes/LinkingRoutes;Ljava/lang/String;ILjava/lang/String;Landroid/content/Intent;)Landroid/content/pm/ShortcutInfo;
```


<a id="5bebf07ac2df5d7e"></a>

## onAppProcessStarted

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/applaunch/InfraAppLaunchOnAppProcessStartedObserver;->onAppProcessStarted(Lcom/linkedin/android/app/FlagshipApplication;)V
```

Path/URL literals (presence does not prove endpoint use): `/help/linkedin/api/shake-for-feedback`, `/lix/lixFrontendTreatmentsV2?action=batchGet`.

<a id="30aefe53e1d1ea6a"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/applaunch/InfraAppLaunchOnAuthenticatedProcessStartedObserver$$ExternalSyntheticLambda0;->run()V
```


<a id="9edbf485111aa0c2"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/common/ui/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="01ed834dee463712"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/infra/common/ui/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="75048e2d94a2bd58"></a>

## get

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get()Ljava/lang/Object;
```


<a id="bb0c514064515b1c"></a>

## get0

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get0()Ljava/lang/Object;
```


<a id="e0a76bd460515d38"></a>

## get1

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get1()Ljava/lang/Object;
```


<a id="d0903a5b933d3aec"></a>

## get2

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get2()Ljava/lang/Object;
```


<a id="2bcbce0241d878eb"></a>

## get3

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get3()Ljava/lang/Object;
```


<a id="4190c97befabdd4b"></a>

## get4

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get4()Ljava/lang/Object;
```


<a id="8d1ac31b1974d13f"></a>

## get6

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get6()Ljava/lang/Object;
```


<a id="ce15f9dc96477e17"></a>

## get7

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get7()Ljava/lang/Object;
```


<a id="cdaada80babc13c9"></a>

## get8

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl$SwitchingProvider;->get8()Ljava/lang/Object;
```


<a id="b7e5c893d9fe45d6"></a>

## adsOptimizationServiceImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.ads.attribution.impl.service.AdsOptimizationServiceImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->adsOptimizationServiceImpl()Lcom/linkedin/android/ads/attribution/impl/service/AdsOptimizationServiceImpl;
```


<a id="f701991e7b703223"></a>

## appreciationModelUtils

DEX: `classes4.dex`. Return: `com.linkedin.android.props.utils.AppreciationModelUtils`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->appreciationModelUtils()Lcom/linkedin/android/props/utils/AppreciationModelUtils;
```


<a id="335d03be480056ec"></a>

## careersGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.graphql.CareersGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->careersGraphQLClient()Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;
```


<a id="cdcd1212bdabdf84"></a>

## coachChatRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.coach.CoachChatRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->coachChatRepository()Lcom/linkedin/android/coach/CoachChatRepository;
```


<a id="b7b4928873ac7772"></a>

## commentActorTransformer

DEX: `classes4.dex`. Return: `com.linkedin.android.conversations.component.comment.actor.CommentActorTransformer`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->commentActorTransformer()Lcom/linkedin/android/conversations/component/comment/actor/CommentActorTransformer;
```


<a id="8218b7bc3d889d59"></a>

## conversationsGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.conversations.graphql.ConversationsGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->conversationsGraphQLClient()Lcom/linkedin/android/conversations/graphql/ConversationsGraphQLClient;
```


<a id="141abe2ebeedb92b"></a>

## conversionServiceImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.ads.attribution.impl.service.ConversionServiceImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->conversionServiceImpl()Lcom/linkedin/android/ads/attribution/impl/service/ConversionServiceImpl;
```


<a id="44af5cc71c9371e5"></a>

## eventsGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.events.graphql.EventsGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->eventsGraphQLClient()Lcom/linkedin/android/events/graphql/EventsGraphQLClient;
```


<a id="41dc8539768aa4d5"></a>

## eventsRepositoryImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.events.EventsRepositoryImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->eventsRepositoryImpl()Lcom/linkedin/android/events/EventsRepositoryImpl;
```


<a id="07498f2df3e357ff"></a>

## feedAnnouncementComponentTransformer

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.framework.transformer.component.announcement.FeedAnnouncementComponentTransformer`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->feedAnnouncementComponentTransformer()Lcom/linkedin/android/feed/framework/transformer/component/announcement/FeedAnnouncementComponentTransformer;
```


<a id="5a81141bcb20dfc6"></a>

## feedDynamicPollCurrentQuestionTransformer

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.framework.plugin.dynamicpoll.FeedDynamicPollCurrentQuestionTransformer`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->feedDynamicPollCurrentQuestionTransformer()Lcom/linkedin/android/feed/framework/plugin/dynamicpoll/FeedDynamicPollCurrentQuestionTransformer;
```


<a id="d79737095b9c511e"></a>

## feedFrameworkGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.framework.graphql.FeedFrameworkGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->feedFrameworkGraphQLClient()Lcom/linkedin/android/feed/framework/graphql/FeedFrameworkGraphQLClient;
```


<a id="c3f45513eff3db98"></a>

## feedInterstitialComponentTransformer

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.framework.transformer.component.interstitial.FeedInterstitialComponentTransformer`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->feedInterstitialComponentTransformer()Lcom/linkedin/android/feed/framework/transformer/component/interstitial/FeedInterstitialComponentTransformer;
```


<a id="45a62f5fcaa10145"></a>

## feedPagesGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.pages.graphql.FeedPagesGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->feedPagesGraphQLClient()Lcom/linkedin/android/feed/pages/graphql/FeedPagesGraphQLClient;
```


<a id="67d9bd5c8c3efb26"></a>

## groupsGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.groups.graphql.GroupsGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->groupsGraphQLClient()Lcom/linkedin/android/groups/graphql/GroupsGraphQLClient;
```


<a id="4c48c76dbd61e144"></a>

## groupsMembershipRepositoryImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.groups.dash.membership.GroupsMembershipRepositoryImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->groupsMembershipRepositoryImpl()Lcom/linkedin/android/groups/dash/membership/GroupsMembershipRepositoryImpl;
```


<a id="0c31bb227121d7c3"></a>

## guideGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.guide.graphql.GuideGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->guideGraphQLClient()Lcom/linkedin/android/guide/graphql/GuideGraphQLClient;
```


<a id="538e77e89162d496"></a>

## invitationsRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.mynetwork.invitations.InvitationsRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->invitationsRepository()Lcom/linkedin/android/mynetwork/invitations/InvitationsRepository;
```


<a id="26350d48b368dba2"></a>

## jobAlertCreatorRepositoryImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobalert.JobAlertCreatorRepositoryImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->jobAlertCreatorRepositoryImpl()Lcom/linkedin/android/careers/jobalert/JobAlertCreatorRepositoryImpl;
```


<a id="306fe1eff3713d9c"></a>

## jobSeekerPreferencesRepositoryImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobalert.JobSeekerPreferencesRepositoryImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->jobSeekerPreferencesRepositoryImpl()Lcom/linkedin/android/careers/jobalert/JobSeekerPreferencesRepositoryImpl;
```


<a id="a8641ba83c3f3d9b"></a>

## marketplacesGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.marketplaces.graphql.MarketplacesGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->marketplacesGraphQLClient()Lcom/linkedin/android/marketplaces/graphql/MarketplacesGraphQLClient;
```


<a id="6c528e53e26bc64f"></a>

## mediaGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.media.graphql.MediaGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->mediaGraphQLClient()Lcom/linkedin/android/media/graphql/MediaGraphQLClient;
```


<a id="f4f9e8ac44e4c342"></a>

## messagingCreateVideoMeetingRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.messaging.videomeeting.MessagingCreateVideoMeetingRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->messagingCreateVideoMeetingRepository()Lcom/linkedin/android/messaging/videomeeting/MessagingCreateVideoMeetingRepository;
```


<a id="b7019c42145d51b9"></a>

## messengerGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.messenger.data.graphql.MessengerGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->messengerGraphQLClient()Lcom/linkedin/android/messenger/data/graphql/MessengerGraphQLClient;
```


<a id="08db2a33154fca3b"></a>

## mynetworkGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.mynetwork.graphql.MynetworkGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->mynetworkGraphQLClient()Lcom/linkedin/android/mynetwork/graphql/MynetworkGraphQLClient;
```


<a id="a34c7b85cf44ec1c"></a>

## notificationsGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.notifications.graphql.NotificationsGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->notificationsGraphQLClient()Lcom/linkedin/android/notifications/graphql/NotificationsGraphQLClient;
```


<a id="417bd7e19bb2f4ed"></a>

## onboardingGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.onboarding.graphql.OnboardingGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->onboardingGraphQLClient()Lcom/linkedin/android/onboarding/graphql/OnboardingGraphQLClient;
```


<a id="43abdf388f080323"></a>

## openToJobsRepositoryImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.opentojobs.OpenToJobsRepositoryImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->openToJobsRepositoryImpl()Lcom/linkedin/android/careers/opentojobs/OpenToJobsRepositoryImpl;
```


<a id="7f7bd4b700786881"></a>

## pagesGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.pages.graphql.PagesGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->pagesGraphQLClient()Lcom/linkedin/android/pages/graphql/PagesGraphQLClient;
```


<a id="ba86488c6064ba18"></a>

## pollActionUtils

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.framework.plugin.poll.PollActionUtils`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->pollActionUtils()Lcom/linkedin/android/feed/framework/plugin/poll/PollActionUtils;
```


<a id="074c784b100f3505"></a>

## premiumGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.premium.graphql.PremiumGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->premiumGraphQLClient()Lcom/linkedin/android/premium/graphql/PremiumGraphQLClient;
```


<a id="a4bb2fc7c333e6d3"></a>

## profileGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.graphql.ProfileGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->profileGraphQLClient()Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;
```


<a id="44f97406f90e53c8"></a>

## profileRepositoryImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.components.ProfileRepositoryImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->profileRepositoryImpl()Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;
```


<a id="e8f64f45692f8a31"></a>

## publishingGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.publishing.graphql.PublishingGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->publishingGraphQLClient()Lcom/linkedin/android/publishing/graphql/PublishingGraphQLClient;
```


<a id="2e8fdb0e31a46b75"></a>

## removeMentionActionHandler

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.framework.action.updateaction.RemoveMentionActionHandler`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->removeMentionActionHandler()Lcom/linkedin/android/feed/framework/action/updateaction/RemoveMentionActionHandler;
```


<a id="e2f3311b28a441e4"></a>

## reportingServiceImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.ads.attribution.impl.service.ReportingServiceImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->reportingServiceImpl()Lcom/linkedin/android/ads/attribution/impl/service/ReportingServiceImpl;
```


<a id="bbf5e2a197b73c74"></a>

## revenueGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.revenue.graphql.RevenueGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->revenueGraphQLClient()Lcom/linkedin/android/revenue/graphql/RevenueGraphQLClient;
```


<a id="9284831720f6dae7"></a>

## sduiAmbryUploaderImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.actions.media.SduiAmbryUploaderImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->sduiAmbryUploaderImpl()Lcom/linkedin/android/infra/sdui/actions/media/SduiAmbryUploaderImpl;
```


<a id="a3bcce3f7401684d"></a>

## sduiOfflineActionExecutor

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.offline.SduiOfflineActionExecutor`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->sduiOfflineActionExecutor()Lcom/linkedin/android/infra/sdui/offline/SduiOfflineActionExecutor;
```


<a id="3e86f74a09cd0108"></a>

## sduiPrefetchHandler

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.prefetch.SduiPrefetchHandler`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->sduiPrefetchHandler()Lcom/linkedin/android/infra/sdui/prefetch/SduiPrefetchHandler;
```


<a id="df9c959136604ff2"></a>

## sduiRequestFactory

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.network.SduiRequestFactory`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->sduiRequestFactory()Lcom/linkedin/android/infra/sdui/network/SduiRequestFactory;
```


<a id="e026d48b9682f125"></a>

## searchGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.search.graphql.SearchGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->searchGraphQLClient()Lcom/linkedin/android/search/graphql/SearchGraphQLClient;
```


<a id="e5b74386860f2e66"></a>

## sharingGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.sharing.graphql.SharingGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->sharingGraphQLClient()Lcom/linkedin/android/sharing/graphql/SharingGraphQLClient;
```


<a id="fd58c4e1125083ff"></a>

## treasuryItemRepositoryImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.edit.treasury.TreasuryItemRepositoryImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->treasuryItemRepositoryImpl()Lcom/linkedin/android/profile/edit/treasury/TreasuryItemRepositoryImpl;
```


<a id="94aa3422df05443d"></a>

## updatesRepositoryConfigFactory

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.framework.repo.updates.UpdatesRepositoryConfigFactory`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ApplicationComponentImpl;->updatesRepositoryConfigFactory()Lcom/linkedin/android/feed/framework/repo/updates/UpdatesRepositoryConfigFactory;
```


<a id="11a26f6bbf23794d"></a>

## get

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImpl$SwitchingProvider;->get()Ljava/lang/Object;
```


<a id="7811098be7bdccec"></a>

## get9$1

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImpl$SwitchingProvider;->get9$1()Ljava/lang/Object;
```


<a id="f762708d0fc0fb4f"></a>

## adsTestAppViewModelFactory

DEX: `classes4.dex`. Return: `com.linkedin.android.ads.testapp.AdsTestAppViewModelFactory`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImpl;->adsTestAppViewModelFactory()Lcom/linkedin/android/ads/testapp/AdsTestAppViewModelFactory;
```


<a id="1d959aa4818ef07a"></a>

## liveMuteManager

DEX: `classes4.dex`. Return: `com.linkedin.android.live.LiveMuteManager`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImpl;->liveMuteManager()Lcom/linkedin/android/live/LiveMuteManager;
```


<a id="8a6559d24e7b0ecd"></a>

## mainFeedScreenCaptureUpdateProvider

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.pages.main.socialshare.MainFeedScreenCaptureUpdateProvider`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImpl;->mainFeedScreenCaptureUpdateProvider()Lcom/linkedin/android/feed/pages/main/socialshare/MainFeedScreenCaptureUpdateProvider;
```


<a id="4324f7e546bb171a"></a>

## mapOfIntegerAndTabPrefetchHandler

DEX: `classes4.dex`. Return: `com.google.common.collect.RegularImmutableMap`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImpl;->mapOfIntegerAndTabPrefetchHandler()Lcom/google/common/collect/RegularImmutableMap;
```


<a id="53f50dca8b35ef54"></a>

## sduiPrefetchHandler

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.prefetch.SduiPrefetchHandler`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImpl;->sduiPrefetchHandler()Lcom/linkedin/android/infra/sdui/prefetch/SduiPrefetchHandler;
```


<a id="6b8b9eff7ed569e8"></a>

## get

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard$SwitchingProvider;->get()Ljava/lang/Object;
```


<a id="1ca3ef7ae737678f"></a>

## get0$2

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard$SwitchingProvider;->get0$2()Ljava/lang/Object;
```


<a id="f54289563c7f47d0"></a>

## get14$1

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard$SwitchingProvider;->get14$1()Ljava/lang/Object;
```


<a id="b09f9387959520e2"></a>

## get16$1

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard$SwitchingProvider;->get16$1()Ljava/lang/Object;
```


<a id="e0cae3f701e8f9c2"></a>

## get18

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard$SwitchingProvider;->get18()Ljava/lang/Object;
```


<a id="976f9060fc46fdc1"></a>

## get8$2

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard$SwitchingProvider;->get8$2()Ljava/lang/Object;
```


<a id="6294481dfdccb799"></a>

## detailedContributionPresenterCreatorImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.conversations.comments.DetailedContributionPresenterCreatorImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard;->detailedContributionPresenterCreatorImpl()Lcom/linkedin/android/conversations/comments/DetailedContributionPresenterCreatorImpl;
```


<a id="d21f2a859ad449d8"></a>

## feedDevSettingListOfDevSetting

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard;->feedDevSettingListOfDevSetting()Ljava/util/List;
```


<a id="43135398d3008275"></a>

## setOfDevSetting

DEX: `classes4.dex`. Return: `com.google.common.collect.ImmutableSet`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard;->setOfDevSetting()Lcom/google/common/collect/ImmutableSet;
```


<a id="8f77df3dc8a32016"></a>

## updateMediaViewerViewPlugin

DEX: `classes4.dex`. Return: `com.linkedin.android.media.pages.mediaviewer.UpdateMediaViewerViewPlugin`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ConstructorInjectingFragmentSubcomponentImplShard;->updateMediaViewerViewPlugin()Lcom/linkedin/android/media/pages/mediaviewer/UpdateMediaViewerViewPlugin;
```


<a id="166eb271b0bbf4fe"></a>

## setOfProvidedValueOfObjectBuilder

DEX: `classes4.dex`. Return: `com.google.common.collect.ImmutableSet`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$SduiFragmentSubcomponentImpl;->setOfProvidedValueOfObjectBuilder()Lcom/google/common/collect/ImmutableSet;
```


<a id="5d63844c83a63d2f"></a>

## setOfProvidedValueOfObjectBuilder

DEX: `classes4.dex`. Return: `com.google.common.collect.ImmutableSet`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$SduiOverlayFragmentSubcomponentImpl;->setOfProvidedValueOfObjectBuilder()Lcom/google/common/collect/ImmutableSet;
```


<a id="819e0cb560edf41a"></a>

## get

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl$SwitchingProvider;->get()Ljava/lang/Object;
```


<a id="774907a64008582c"></a>

## get0$5

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl$SwitchingProvider;->get0$5()Ljava/lang/Object;
```


<a id="ece51fb81302a422"></a>

## get1$5

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl$SwitchingProvider;->get1$5()Ljava/lang/Object;
```


<a id="71d844763578c827"></a>

## get3$3

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl$SwitchingProvider;->get3$3()Ljava/lang/Object;
```


<a id="b8472492c64b56fa"></a>

## get4$3

DEX: `classes4.dex`. Return: `com.linkedin.android.architecture.feature.FeatureViewModel`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl$SwitchingProvider;->get4$3()Lcom/linkedin/android/architecture/feature/FeatureViewModel;
```


<a id="f2cc69bca3f23c86"></a>

## adaptiveTabsFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.home.bottomnav.AdaptiveTabsFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->adaptiveTabsFeature()Lcom/linkedin/android/home/bottomnav/AdaptiveTabsFeature;
```


<a id="5c13115e40fe33de"></a>

## coachSplashRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.coach.CoachSplashRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->coachSplashRepository()Lcom/linkedin/android/coach/CoachSplashRepository;
```


<a id="2339189cf67d7390"></a>

## contentFirstProfileFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.contentfirst.ContentFirstProfileFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->contentFirstProfileFeature()Lcom/linkedin/android/profile/contentfirst/ContentFirstProfileFeature;
```


<a id="0185bd8d52e414a4"></a>

## contributionEditorFeatureImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.conversations.comments.contribution.ContributionEditorFeatureImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->contributionEditorFeatureImpl()Lcom/linkedin/android/conversations/comments/contribution/ContributionEditorFeatureImpl;
```


<a id="29efa0a1a7775eaa"></a>

## creatorDashboardFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.creator.experience.dashboard.CreatorDashboardFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->creatorDashboardFeature()Lcom/linkedin/android/creator/experience/dashboard/CreatorDashboardFeature;
```


<a id="80b537cf83fc888c"></a>

## feedDebugResponseFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.pages.mock.FeedDebugResponseFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->feedDebugResponseFeature()Lcom/linkedin/android/feed/pages/mock/FeedDebugResponseFeature;
```


<a id="4f68da585d7de875"></a>

## formsFeatureImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.forms.FormsFeatureImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->formsFeatureImpl()Lcom/linkedin/android/forms/FormsFeatureImpl;
```


<a id="ee9f6e2093e974a2"></a>

## groupsEntityFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.groups.dash.entity.GroupsEntityFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->groupsEntityFeature()Lcom/linkedin/android/groups/dash/entity/GroupsEntityFeature;
```


<a id="630caf2c80b30877"></a>

## homeNavPanelFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.home.navpanel.HomeNavPanelFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->homeNavPanelFeature()Lcom/linkedin/android/home/navpanel/HomeNavPanelFeature;
```


<a id="a79e3cf2aa21c60f"></a>

## internalPreferencesRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.learning.jobpreferences.internalpreferences.InternalPreferencesRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->internalPreferencesRepository()Lcom/linkedin/android/learning/jobpreferences/internalpreferences/InternalPreferencesRepository;
```


<a id="1a52640cb65b4b3d"></a>

## interventionFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.trust.intervention.InterventionFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->interventionFeature()Lcom/linkedin/android/trust/intervention/InterventionFeature;
```


<a id="152224030f2eb7fb"></a>

## jobAlertCardFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobdetail.JobAlertCardFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->jobAlertCardFeature()Lcom/linkedin/android/careers/jobdetail/JobAlertCardFeature;
```


<a id="9fa6577a37f2486a"></a>

## jobApplyFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobapply.JobApplyFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->jobApplyFeature()Lcom/linkedin/android/careers/jobapply/JobApplyFeature;
```


<a id="8fae7f095b4f3f22"></a>

## jobDetailConnectionsListFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobdetail.JobDetailConnectionsListFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->jobDetailConnectionsListFeature()Lcom/linkedin/android/careers/jobdetail/JobDetailConnectionsListFeature;
```


<a id="d150d8c4c87583c1"></a>

## jobDetailSectionFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobdetail.JobDetailSectionFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->jobDetailSectionFeature()Lcom/linkedin/android/careers/jobdetail/JobDetailSectionFeature;
```


<a id="0decf29780648102"></a>

## jobPreferencesFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobpreferences.JobPreferencesFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->jobPreferencesFeature()Lcom/linkedin/android/careers/jobpreferences/JobPreferencesFeature;
```


<a id="9db9b7bac95024af"></a>

## jobSearchHomeFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobsearch.home.JobSearchHomeFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->jobSearchHomeFeature()Lcom/linkedin/android/careers/jobsearch/home/JobSearchHomeFeature;
```


<a id="d4bcf93f24cff199"></a>

## jobseekerFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.creator.experience.growth.JobseekerFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->jobseekerFeature()Lcom/linkedin/android/creator/experience/growth/JobseekerFeature;
```


<a id="b00355e6e6ca060f"></a>

## jserpRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobsearch.jserp.JserpRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->jserpRepository()Lcom/linkedin/android/careers/jobsearch/jserp/JserpRepository;
```


<a id="f9a772f20abe93d4"></a>

## landingPagesRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.landingpages.LandingPagesRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->landingPagesRepository()Lcom/linkedin/android/landingpages/LandingPagesRepository;
```


<a id="8dc57d743d1698df"></a>

## learningRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.learning.LearningRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->learningRepository()Lcom/linkedin/android/learning/LearningRepository;
```


<a id="e03977a95a5b3e95"></a>

## learningWatchpadVideoFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.learning.watchpad.LearningWatchpadVideoFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->learningWatchpadVideoFeature()Lcom/linkedin/android/learning/watchpad/LearningWatchpadVideoFeature;
```


<a id="57a8309a4201804f"></a>

## libraFeatureImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.libra.LibraFeatureImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->libraFeatureImpl()Lcom/linkedin/android/libra/LibraFeatureImpl;
```


<a id="d8f48fe698121ae1"></a>

## mainFeedUpdatesFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.feed.pages.main.MainFeedUpdatesFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->mainFeedUpdatesFeature()Lcom/linkedin/android/feed/pages/main/MainFeedUpdatesFeature;
```


<a id="c390b405a3788067"></a>

## nextBestActionsFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.nba.NextBestActionsFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->nextBestActionsFeature()Lcom/linkedin/android/careers/nba/NextBestActionsFeature;
```


<a id="b61188920d956211"></a>

## onboardingEducationFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.growth.onboarding.positioneducation.OnboardingEducationFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->onboardingEducationFeature()Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingEducationFeature;
```


<a id="40d276c4c2b89fdb"></a>

## onboardingGeoLocationFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.growth.onboarding.location.OnboardingGeoLocationFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->onboardingGeoLocationFeature()Lcom/linkedin/android/growth/onboarding/location/OnboardingGeoLocationFeature;
```


<a id="f5d7e4b4de3f02ac"></a>

## onboardingOpenToFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.growth.onboarding.opento.OnboardingOpenToFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->onboardingOpenToFeature()Lcom/linkedin/android/growth/onboarding/opento/OnboardingOpenToFeature;
```


<a id="3f2aca5bc9674b38"></a>

## onboardingPositionEducationFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.growth.onboarding.positioneducation.OnboardingPositionEducationFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->onboardingPositionEducationFeature()Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionEducationFeature;
```


<a id="358f3e1398974056"></a>

## onboardingPositionFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.growth.onboarding.positioneducation.OnboardingPositionFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->onboardingPositionFeature()Lcom/linkedin/android/growth/onboarding/positioneducation/OnboardingPositionFeature;
```


<a id="84663bbcce237980"></a>

## openToInternalPreferencesDetailsFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.learning.jobpreferences.internalpreferences.OpenToInternalPreferencesDetailsFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->openToInternalPreferencesDetailsFeature()Lcom/linkedin/android/learning/jobpreferences/internalpreferences/OpenToInternalPreferencesDetailsFeature;
```


<a id="ba76c44a106b20e2"></a>

## organizationProductAddSkillManager

DEX: `classes4.dex`. Return: `com.linkedin.android.pages.member.productsmarketplace.addskill.OrganizationProductAddSkillManager`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->organizationProductAddSkillManager()Lcom/linkedin/android/pages/member/productsmarketplace/addskill/OrganizationProductAddSkillManager;
```


<a id="2f85e8fe05dc90d1"></a>

## pagesAdminFollowingTabFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.pages.admin.managefollowing.tab.PagesAdminFollowingTabFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->pagesAdminFollowingTabFeature()Lcom/linkedin/android/pages/admin/managefollowing/tab/PagesAdminFollowingTabFeature;
```


<a id="1dc37613788b8105"></a>

## pagesAdminManageFollowingFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.pages.admin.managefollowing.PagesAdminManageFollowingFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->pagesAdminManageFollowingFeature()Lcom/linkedin/android/pages/admin/managefollowing/PagesAdminManageFollowingFeature;
```


<a id="8ce88ca4272f33aa"></a>

## pagesMemberEmployeeInviteFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.pages.member.employee.PagesMemberEmployeeInviteFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->pagesMemberEmployeeInviteFeature()Lcom/linkedin/android/pages/member/employee/PagesMemberEmployeeInviteFeature;
```


<a id="c268989836416fd8"></a>

## payPreferencesFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobpreferences.paypreferences.PayPreferencesFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->payPreferencesFeature()Lcom/linkedin/android/careers/jobpreferences/paypreferences/PayPreferencesFeature;
```


<a id="c6d53a003608c09f"></a>

## postApplyEqualEmploymentOpportunityCommissionFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobapply.PostApplyEqualEmploymentOpportunityCommissionFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->postApplyEqualEmploymentOpportunityCommissionFeature()Lcom/linkedin/android/careers/jobapply/PostApplyEqualEmploymentOpportunityCommissionFeature;
```


<a id="a3ccf1d579cce53f"></a>

## promoFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.promo.PromoFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->promoFeature()Lcom/linkedin/android/promo/PromoFeature;
```


<a id="455c42e55533d412"></a>

## pymkFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.mynetwork.pymk.PymkFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->pymkFeature()Lcom/linkedin/android/mynetwork/pymk/PymkFeature;
```


<a id="f576c017380480a7"></a>

## semanticSearchLocationDistanceFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.careers.jobsearch.semantic.SemanticSearchLocationDistanceFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->semanticSearchLocationDistanceFeature()Lcom/linkedin/android/careers/jobsearch/semantic/SemanticSearchLocationDistanceFeature;
```


<a id="9a6fe6ab619ad52c"></a>

## shakyAutoSuggestedEmployeeFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.shaky.ShakyAutoSuggestedEmployeeFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->shakyAutoSuggestedEmployeeFeature()Lcom/linkedin/android/infra/shaky/ShakyAutoSuggestedEmployeeFeature;
```


<a id="a0e3bf26e5a84394"></a>

## skillAssessmentRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.assessments.skillassessment.SkillAssessmentRepository`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->skillAssessmentRepository()Lcom/linkedin/android/assessments/skillassessment/SkillAssessmentRepository;
```


<a id="842f62d4b3e8dccc"></a>

## sponsoredInMailFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.messaging.messagelist.SponsoredInMailFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->sponsoredInMailFeature()Lcom/linkedin/android/messaging/messagelist/SponsoredInMailFeature;
```


<a id="b8bcda3db6300272"></a>

## verificationEntryPointFeatureImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.verification.entrypoint.VerificationEntryPointFeatureImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImpl;->verificationEntryPointFeatureImpl()Lcom/linkedin/android/verification/entrypoint/VerificationEntryPointFeatureImpl;
```


<a id="ee727ee17b52ae90"></a>

## get

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard$SwitchingProvider;->get()Ljava/lang/Object;
```


<a id="b3eca5da817023fd"></a>

## get0$6

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard$SwitchingProvider;->get0$6()Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/FlagshipSearchIntent;`. See the model inventory for field types.

<a id="dd9a414eae871797"></a>

## profileBuilderStepsFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.edit.builder.ProfileBuilderStepsFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard;->profileBuilderStepsFeature()Lcom/linkedin/android/profile/edit/builder/ProfileBuilderStepsFeature;
```


<a id="17e68871ed97c9c9"></a>

## profileFeatureImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.components.ProfileFeatureImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard;->profileFeatureImpl()Lcom/linkedin/android/profile/components/ProfileFeatureImpl;
```


<a id="91fd6b4ca4fa3c41"></a>

## profileImageViewerFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.photo.view.ProfileImageViewerFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard;->profileImageViewerFeature()Lcom/linkedin/android/profile/photo/view/ProfileImageViewerFeature;
```


<a id="8cab465131d47887"></a>

## profileTopLevelFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.toplevel.ProfileTopLevelFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard;->profileTopLevelFeature()Lcom/linkedin/android/profile/toplevel/ProfileTopLevelFeature;
```


<a id="d175699cff14700c"></a>

## resumeToProfileFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.profile.edit.resumetoprofile.onboarding.ResumeToProfileFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard;->resumeToProfileFeature()Lcom/linkedin/android/profile/edit/resumetoprofile/onboarding/ResumeToProfileFeature;
```


<a id="e0a27267d0337fc8"></a>

## searchSharedFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.search.shared.SearchSharedFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard;->searchSharedFeature()Lcom/linkedin/android/search/shared/SearchSharedFeature;
```


<a id="a03f47d0116cc8a9"></a>

## stepFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.trust.reporting.StepFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard;->stepFeature()Lcom/linkedin/android/trust/reporting/StepFeature;
```


<a id="be82b52f364612ec"></a>

## typeaheadSkillAssessmentSearchFeature

DEX: `classes4.dex`. Return: `com.linkedin.android.typeahead.assessments.TypeaheadSkillAssessmentSearchFeature`.

```text
Lcom/linkedin/android/infra/components/DaggerApplicationComponent$ViewModelSubcomponentImplShard;->typeaheadSkillAssessmentSearchFeature()Lcom/linkedin/android/typeahead/assessments/TypeaheadSkillAssessmentSearchFeature;
```


<a id="d6769e3dc29d29f5"></a>

## callTreeGenerator

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.data.CallTreeGeneratorImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerInfraApplicationDependencies$InfraApplicationDependenciesImpl;->callTreeGenerator()Lcom/linkedin/android/infra/data/CallTreeGeneratorImpl;
```


<a id="414dbec6a226ed67"></a>

## graphQLUtilImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.graphql.GraphQLUtilImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerInfraApplicationDependencies$InfraApplicationDependenciesImpl;->graphQLUtilImpl()Lcom/linkedin/android/infra/graphql/GraphQLUtilImpl;
```


<a id="a5970fb518473f9e"></a>

## infraGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.graphql.InfraGraphQLClient`.

```text
Lcom/linkedin/android/infra/components/DaggerInfraApplicationDependencies$InfraApplicationDependenciesImpl;->infraGraphQLClient()Lcom/linkedin/android/infra/graphql/InfraGraphQLClient;
```


<a id="f74d92320a288e6a"></a>

## qualtricsSurveyRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.qualtricssurvey.QualtricsSurveyRepositoryImpl`.

```text
Lcom/linkedin/android/infra/components/DaggerInfraApplicationDependencies$InfraApplicationDependenciesImpl;->qualtricsSurveyRepository()Lcom/linkedin/android/infra/qualtricssurvey/QualtricsSurveyRepositoryImpl;
```


<a id="27f6250ccd69d92b"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/compose/PresenterContentKt$$ExternalSyntheticLambda5;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/Me;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/sdui/viewdata/dataviz/common/KeyData$Categorical;`, `Lcom/linkedin/sdui/viewdata/text/TextModelViewData;`. See the model inventory for field types.

<a id="36e775b1639b5fba"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/compose/ui/BannerManager$$ExternalSyntheticLambda2;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="eed1a4a0a91fd87b"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/consistency/ConsistentFlowKt$asConsistentFlowInternal$lambda$0$$inlined$map$2$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="3964912785b0c433"></a>

## trackServerInfoHeader

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/crashreporter/CrashReporterImpl;->trackServerInfoHeader(Ljava/util/Map;)V
```


<a id="554bf68ecca9595b"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/Assets;-><init>(Ljava/lang/String;ILjava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/`.

<a id="b01890f04b6d7ef3"></a>

## generateCallTree

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/data/CallTreeGeneratorImpl;->generateCallTree(Landroid/content/Context;Ljava/util/List;)Ljava/lang/String;
```

Central routes: `LAUNCH_ALERT`.

<a id="e36d43c71703bf9c"></a>

## onResponse

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/DefaultModelListener;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="1c181e6d4185b3bc"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/FlagshipCacheRepositoryManager;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="0e748d17d02e0a8f"></a>

## delete

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/data/FlagshipCacheRepositoryManager;->delete(Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="35069c4fd57a6751"></a>

## read

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/data/FlagshipCacheRepositoryManager;->read(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="257c2695beb19b48"></a>

## read

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/data/FlagshipCacheRepositoryManager;->read(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;Ljava/lang/String;Z)Landroidx/lifecycle/LiveData;
```


<a id="3e0ba9c3a4a47880"></a>

## write

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/data/FlagshipCacheRepositoryManager;->write(Ljava/lang/String;Lcom/linkedin/data/lite/RecordTemplate;)Landroidx/lifecycle/LiveData;
```


<a id="8a149e99354f62eb"></a>

## writeImmediately

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/data/FlagshipCacheRepositoryManager;->writeImmediately(Lcom/linkedin/data/lite/RecordTemplate;)Landroidx/lifecycle/LiveData;
```


<a id="29c6064dc342ea68"></a>

## onResponse

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/FlagshipDataManager$$ExternalSyntheticLambda1;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/feed/framework/plugin/scheduledlivecontent/ScheduledContentViewerStateToggleRequester;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobCardUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningVideoPlayMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/appactivations/DynamicAppIconInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/appactivations/DynamicAppIconType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/smallbusiness/PremiumSmallBusinessProspectSaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/scheduledcontent/ScheduledContentViewerStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/MediaTranscript;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/documentcontent/Document;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/FollowingInfo$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/FollowingInfo;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/FollowingType;`, `Lcom/linkedin/android/pegasus/gen/voyager/contentcreation/shared/MediaAssetStatus;`. See the model inventory for field types.

<a id="2402607a4a3239d6"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/FlagshipDataManager;-><init>(Lcom/linkedin/android/datamanager/interfaces/NetworkDataStore;Lcom/linkedin/android/datamanager/interfaces/LocalDataStore;Lcom/linkedin/consistency/ConsistencyManager;Lcom/linkedin/android/datamanager/DataResponseParserFactory;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/rumclient/RUMClient;Lcom/linkedin/android/infra/network/InternetConnectionMonitor;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/infra/data/GraphQLRequestLogger;Lcom/linkedin/android/tracer/resourceload/NetworkResourceErrorClassifier;Lcom/linkedin/android/tracer/resourceload/ResourceLoadTracer;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/lixclient/LixManager;)V
```


<a id="3dbc0138cbefabf7"></a>

## getErrorModel

DEX: `classes3.dex`. Return: `com.linkedin.data.lite.RecordTemplate`.

```text
Lcom/linkedin/android/infra/data/FlagshipDataManager;->getErrorModel(Lcom/linkedin/android/datamanager/DataManagerException;Lcom/linkedin/data/lite/DataTemplateBuilder;)Lcom/linkedin/data/lite/RecordTemplate;
```


<a id="a2ae5e10d5f797a6"></a>

## getErrorResponse

DEX: `classes3.dex`. Return: `com.linkedin.android.pegasus.gen.restli.common.ErrorResponse`.

```text
Lcom/linkedin/android/infra/data/FlagshipDataManager;->getErrorResponse(Lcom/linkedin/android/datamanager/DataManagerException;)Lcom/linkedin/android/pegasus/gen/restli/common/ErrorResponse;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/restli/common/ErrorResponse;`. See the model inventory for field types.

<a id="962d15d295d61b10"></a>

## getUserVisibleException

DEX: `classes3.dex`. Return: `com.linkedin.android.infra.shared.VoyagerUserVisibleException`.

```text
Lcom/linkedin/android/infra/data/FlagshipDataManager;->getUserVisibleException(Lcom/linkedin/android/datamanager/DataManagerException;)Lcom/linkedin/android/infra/shared/VoyagerUserVisibleException;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/restli/common/ErrorResponse;`. See the model inventory for field types.

<a id="1f3f2c8d508d9cb0"></a>

## reportMissingPageKey

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/FlagshipDataManager;->reportMissingPageKey(Lcom/linkedin/android/datamanager/DataRequest;)V
```

Path/URL literals (presence does not prove endpoint use): `/voyager/api/`.

<a id="0da63c61075e230a"></a>

## submit

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/FlagshipDataManager;->submit(Lcom/linkedin/android/datamanager/DataRequest$Builder;)V
```


<a id="e6eb891cf19a8a40"></a>

## submit

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/FlagshipDataManager;->submit(Lcom/linkedin/android/datamanager/DataRequest;)V
```


<a id="10bdb378741de83a"></a>

## getAuthUrl

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;->getAuthUrl()Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="ad86bafa11374a61"></a>

## getBaseUrl

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;->getBaseUrl()Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="4188c8068a64f8ad"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/RecordParceler;-><clinit>()V
```


<a id="7d5d60d9d17c73ee"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/data/UnionParceler;-><clinit>()V
```


<a id="f25408d9a016b2fc"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/debug/ui/ConfigureServerDebugFragment;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `https://qprod.www.linkedin.com`, `https://www.linkedin-ei.com`, `https://www.linkedin.com`.

<a id="ffb6e76233ef4539"></a>

## onSettingSelected

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/developer/DownloadLatestDebugBuildDevSetting;->onSettingSelected(Lcom/linkedin/android/dev/settings/DevSettingsListFragment;)V
```

Path/URL literals (presence does not prove endpoint use): `https://go.corp.linkedin.com/vaalphadebug`.

<a id="affea156e83afad6"></a>

## overlayDevSettings

DEX: `classes4.dex`. Return: `java.util.Set`.

```text
Lcom/linkedin/android/infra/developer/InfraDevSettingsModule;->overlayDevSettings(Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/lixclient/LixManager;Landroid/content/Context;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/lixclient/GuestLixManager;Lcom/linkedin/android/lixclient/PagesLixManager;Lcom/linkedin/android/infra/sdui/action/CollectionActionDebugController;Lcom/linkedin/android/infra/sdui/utils/collections/CollectionActionsOverlayViewFactory;)Ljava/util/Set;
```


<a id="ffc6611c15a809b9"></a>

## provideDevSettings

DEX: `classes4.dex`. Return: `java.util.Set`.

```text
Lcom/linkedin/android/infra/developer/InfraDevSettingsModule;->provideDevSettings(Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/lixclient/GuestLixManager;Lcom/linkedin/android/lixclient/LixManager;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/infra/home/HomeSharedPreferences;Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/consistency/ConsistencyManager;Lcom/linkedin/android/shaky/Shaky;Lcom/linkedin/android/infra/app/AppBuildConfig;Lcom/linkedin/android/infra/navigation/NavigationController;)Ljava/util/Set;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachPremiumTierUsecaseType;`. See the model inventory for field types.

<a id="5877e3bd07cc6ad6"></a>

## onSettingSelected

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/developer/TalentSDUIScreenSelectorDevSetting;->onSettingSelected(Lcom/linkedin/android/dev/settings/DevSettingsListFragment;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="74e49af1d62ba0d7"></a>

## getGdprNoticeManager

DEX: `classes3.dex`. Return: `com.linkedin.android.gdprnotice.GdprNoticeManager`.

```text
Lcom/linkedin/android/infra/gdpr/GdprNoticeUIManagerImpl;->getGdprNoticeManager()Lcom/linkedin/android/gdprnotice/GdprNoticeManager;
```


<a id="cb9f0e43fe7c3513"></a>

## shouldDisplayNotice

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/gdpr/GdprNoticeUIManagerImpl;->shouldDisplayNotice(Lcom/linkedin/gen/avro2pegasus/events/settings/NoticeType;Lcom/linkedin/android/infra/gdpr/GdprNoticeUIManager$Callback;)V
```

Path/URL literals (presence does not prove endpoint use): `/psettings/policy/notices`.

<a id="b7deb86360dc2df0"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/gms/GeoLocatorImpl$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="aab9a9fa288aa4ae"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/graphql/BaseGraphQLClient$Companion;-><init>(I)V
```


<a id="a4f8b7973ef7d64d"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/graphql/BaseGraphQLClient;-><clinit>()V
```


<a id="8b428529048bca99"></a>

## generateRequestBuilder

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/infra/graphql/BaseGraphQLClient;->generateRequestBuilder(Lcom/linkedin/graphql/client/Query;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="660a64424a980dd0"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/graphql/InfraGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerCoachDashDigest.4f9c661d0778e26aa032d27fc22b8986`, `voyagerCoachDashGaiRealtimeDecoration.68a20c7660a750d7988ecfd069df8b03`, `voyagerCoachDashHistory.618886f0c3360a1e04b5459071e959a5`, `voyagerCoachDashHistory.dc70f7766d12ce299dfc5185b1791ddd`, `voyagerCoachDashOnboarding.0ef95407feac5328254d1171d0e3bf0f`, `voyagerCoachDashPrompt.4e9bf9bb1fc991c31c273825a9f7e9a3`, `voyagerCoachDashPrompt.8d03da15e1912222ae7b7d399146d5f5`, `voyagerDashLaunchAlerts.94ed7129764ae5e969eb41f6cb512b83`, `voyagerDashMySettings.4cc7d776a7c308fabcdbaffb0057cb98`, `voyagerIdentityDashProfiles.7186fe864099dc0343c4b65e736363e9`, `voyagerIdentityDashProfiles.c373419325b0571f409fac35a93e7353`, `voyagerOnboardingDashDynamicAppIcon.3efaddda9a0c4bb80823cda4f24e9cae`, `voyagerSegmentsDashChameleonSegment.1de526acedae678b11009938016399df`.

<a id="b5f4a0343f9f6de2"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/graphql/InfraGraphQLClient;-><init>()V
```


<a id="330cd7c0061ccf5d"></a>

## coachChat

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/infra/graphql/InfraGraphQLClient;->coachChat(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachQueryContextV2ForInput;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `interactionId` | `parameter:arg0` | Unknown |
| `queryText` | `parameter:arg1` | Unknown |
| `sessionId` | `parameter:arg2` | Unknown |
| `queryContext` | `register:v6` | Unknown |

Persisted queries: `voyagerCoachDashPrompt.8d03da15e1912222ae7b7d399146d5f5`.
Response fields: `doPromptV4CoachDashPrompt`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/coach/CoachRealtimeResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="cae06851d3fef159"></a>

## launchAlerts

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/infra/graphql/InfraGraphQLClient;->launchAlerts()Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Persisted queries: `voyagerDashLaunchAlerts.94ed7129764ae5e969eb41f6cb512b83`.
Response fields: `dashLaunchAlertsByLaunchAlerts`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/LaunchAlert;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="fbc037c6e180dfb9"></a>

## mySettings

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/infra/graphql/InfraGraphQLClient;->mySettings()Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Persisted queries: `voyagerDashMySettings.4cc7d776a7c308fabcdbaffb0057cb98`.
Response fields: `dashMySettings`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/MySettings;`. See the model inventory for field types.

<a id="e4643b92119a80f7"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/lix/ComposeLixKt$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```

Central routes: `GRAPHQL`.

<a id="fa6d05e6ef640282"></a>

## addFeedbackAttachment

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/mediaupload/MediaUploader;->addFeedbackAttachment(Landroid/net/Uri;Lcoil3/disk/DiskLruCache$Editor;)V
```


<a id="cdae47bceee8b035"></a>

## submitFeedback

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/mediaupload/MediaUploader;->submitFeedback(Ljava/util/AbstractList;Ljava/util/List;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/infra/mediaupload/MediaUploader$ShakyFeedbackListener;Ljava/util/ArrayList;)V
```

Path/URL literals (presence does not prove endpoint use): `/help/linkedin/api/shake-for-feedback`.

<a id="6b3e4cea3ab832c5"></a>

## tryExtract

DEX: `classes6.dex`. Return: `com.android.billingclient.api.zzcr`.

```text
Lcom/linkedin/android/infra/metrics/PemNetworkRequestExceptionExtractorImpl;->tryExtract(Ljava/lang/Throwable;)Lcom/android/billingclient/api/zzcr;
```


<a id="bb2762090a4693ed"></a>

## attachToGraphQLRequestBuilder

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/metrics/PemReporterUtil;->attachToGraphQLRequestBuilder(Lcom/linkedin/android/datamanager/DataRequest$Builder;Lcom/linkedin/android/pem/PemTracker;Ljava/util/Set;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="f67f71571e0a84a2"></a>

## attachToRequestBuilder

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/metrics/PemReporterUtil;->attachToRequestBuilder(Lcom/linkedin/android/datamanager/DataRequest$Builder;Lcom/linkedin/android/pem/PemTracker;Ljava/util/Set;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/List;)V
```


<a id="01b3be973db9d0c4"></a>

## deeplinkHelper

DEX: `classes4.dex`. Return: `com.linkedin.android.deeplink.helper.DeeplinkHelper`.

```text
Lcom/linkedin/android/infra/modules/ApplicationModule;->deeplinkHelper(Landroid/content/Context;Lcom/linkedin/android/growth/onboarding/OnboardingIntent;Lcom/linkedin/android/home/HomeIntent;Lcom/linkedin/android/l2m/deeplink/ContactsProxyIntent;Lcom/linkedin/android/mynetwork/ConnectedIntent;Lcom/linkedin/android/mynetwork/invitations/InvitationsIntent;Lcom/linkedin/android/mynetwork/heathrow/InviteAcceptIntent;Lcom/linkedin/android/mynetwork/heathrow/connectflow/AcceptedInvitationIntent;Lcom/linkedin/android/mynetwork/heathrow/SendInviteIntent;Lcom/linkedin/android/mynetwork/heathrow/InviteIgnoreIntent;Lcom/linkedin/android/premium/uam/shared/WvmpIntentBuilder;Lcom/linkedin/android/messaging/messagelist/MessageListLeverIntent;Lcom/linkedin/android/messaging/compose/ComposeLeverIntent;Lcom/linkedin/android/premium/uam/chooser/ChooserIntent;Lcom/linkedin/android/mynetwork/home/PymkIntent;Lcom/linkedin/android/infra/navigation/DeeplinkNavigationIntent;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/lix/LixHelper;)Lcom/linkedin/android/deeplink/helper/DeeplinkHelper;
```


<a id="7c76e0cbf7a5a20c"></a>

## presenceSettingsManager

DEX: `classes4.dex`. Return: `com.linkedin.android.presencesettings.PresenceSettingsManager`.

```text
Lcom/linkedin/android/infra/modules/ApplicationModule;->presenceSettingsManager(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Landroid/content/Context;)Lcom/linkedin/android/presencesettings/PresenceSettingsManager;
```


<a id="9e865d5bf929d1e6"></a>

## realtimeGraphQLHeaderProvider

DEX: `classes4.dex`. Return: `com.linkedin.android.messaging.realtime.RealtimeGraphQLHeaderProvider`.

```text
Lcom/linkedin/android/infra/modules/ApplicationModule;->realtimeGraphQLHeaderProvider()Lcom/linkedin/android/messaging/realtime/RealtimeGraphQLHeaderProvider;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/realtimefrontend/GraphQLQueryParams$Builder;`. See the model inventory for field types.

<a id="7c73ca3fa688961b"></a>

## semaphoreNetworkManager

DEX: `classes4.dex`. Return: `com.linkedin.android.semaphore.api.NetworkManager`.

```text
Lcom/linkedin/android/infra/modules/ApplicationModule;->semaphoreNetworkManager(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/datamanager/DataRequestBodyFactory;Lcom/linkedin/android/datamanager/DataResponseParserFactory;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;)Lcom/linkedin/android/semaphore/api/NetworkManager;
```


<a id="33c6f9041bd4b79b"></a>

## addCookiesToCookieManager

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/modules/AuthModule$1;->addCookiesToCookieManager(Landroid/webkit/CookieManager;)V
```

Path/URL literals (presence does not prove endpoint use): `https://`.

<a id="4b5501186bc63df1"></a>

## getCookie

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/modules/AuthModule$1;->getCookie(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `http://`.

<a id="d34d0380f8c2633c"></a>

## performGET

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/modules/AuthModule$1;->performGET(Ljava/lang/String;Ljava/util/Map;Lcom/linkedin/android/liauthlib/network/HttpOperationListener;)V
```


<a id="509eab9da3c2ae73"></a>

## performGET

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/modules/AuthModule$1;->performGET(Ljava/lang/String;Ljava/util/Map;Lcom/linkedin/android/liauthlib/network/HttpOperationListener;Lcom/linkedin/android/liauthlib/network/PemRawResponseListener;)V
```


<a id="7e5f3a81a9c09db2"></a>

## performPOST

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/modules/AuthModule$1;->performPOST(Ljava/lang/String;Ljava/util/Map;I[BLcom/linkedin/android/liauthlib/network/HttpOperationListener;)V
```


<a id="e080461d9f791ee4"></a>

## performPOST

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/modules/AuthModule$1;->performPOST(Ljava/lang/String;Ljava/util/Map;I[BLcom/linkedin/android/liauthlib/network/HttpOperationListener;Lcom/linkedin/android/liauthlib/network/PemRawResponseListener;)V
```


<a id="8205edaa0631f750"></a>

## authHttpStack

DEX: `classes4.dex`. Return: `com.linkedin.android.liauthlib.network.HttpStack`.

```text
Lcom/linkedin/android/infra/modules/AuthModule;->authHttpStack(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Landroid/content/Context;Lcom/linkedin/android/infra/network/IntegrityTokenHolder;Ldagger/Lazy;)Lcom/linkedin/android/liauthlib/network/HttpStack;
```


<a id="8c08cb10b34bcc4a"></a>

## provideDataRequestBodyFactory

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequestBodyFactory`.

```text
Lcom/linkedin/android/infra/modules/DataManagerModule;->provideDataRequestBodyFactory(Lcom/linkedin/android/datamanager/DataManagerSymbolTableProvider;)Lcom/linkedin/android/datamanager/DataRequestBodyFactory;
```


<a id="e067f6e98d39d1d9"></a>

## provideDataResponseParserFactory

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataResponseParserFactory`.

```text
Lcom/linkedin/android/infra/modules/DataManagerModule;->provideDataResponseParserFactory(Lcom/linkedin/android/datamanager/DataManagerSymbolTableProvider;)Lcom/linkedin/android/datamanager/DataResponseParserFactory;
```


<a id="1022c1aea8e9cc09"></a>

## provideNetworkDataStore

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.interfaces.NetworkDataStore`.

```text
Lcom/linkedin/android/infra/modules/DataManagerModule;->provideNetworkDataStore(Landroid/content/Context;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/datamanager/DataRequestBodyFactory;Lcom/linkedin/android/datamanager/DataResponseParserFactory;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;)Lcom/linkedin/android/datamanager/interfaces/NetworkDataStore;
```


<a id="1a1d10aad62b16ef"></a>

## provideSymbolTableProvider

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataManagerSymbolTableProvider`.

```text
Lcom/linkedin/android/infra/modules/DataManagerModule;->provideSymbolTableProvider()Lcom/linkedin/android/datamanager/DataManagerSymbolTableProvider;
```


<a id="970be8d05bf0da09"></a>

## provideInfraGraphQLClient

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.graphql.InfraGraphQLClient`.

```text
Lcom/linkedin/android/infra/modules/InfraGraphQLModule;->provideInfraGraphQLClient(Lcom/linkedin/android/infra/graphql/GraphQLUtil;)Lcom/linkedin/android/infra/graphql/InfraGraphQLClient;
```


<a id="76572a63bd97dac3"></a>

## authenticatedLixManager

DEX: `classes4.dex`. Return: `com.linkedin.android.lixclient.LixManager`.

```text
Lcom/linkedin/android/infra/modules/LixModule$Fakeable;->authenticatedLixManager(Landroid/content/Context;Ljava/util/concurrent/ScheduledExecutorService;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/lixclient/PersistentLixStorage;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/litrackinglib/metric/Tracker;Ljava/util/Set;Lcom/linkedin/android/infra/lix/LixStore;Lcom/linkedin/android/infra/CrashLoopRegistry;)Lcom/linkedin/android/lixclient/LixManager;
```


<a id="e68e5117532d2af8"></a>

## guestLixManager

DEX: `classes4.dex`. Return: `com.linkedin.android.lixclient.GuestLixManager`.

```text
Lcom/linkedin/android/infra/modules/LixModule$Fakeable;->guestLixManager(Landroid/content/Context;Ljava/util/concurrent/ScheduledExecutorService;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/litrackinglib/metric/Tracker;Ljava/util/Set;Lcom/linkedin/android/infra/lix/LixStore;Lcom/linkedin/android/lixclient/PersistentLixStorage;Lcom/linkedin/android/lixclient/PersistentLixStorage;)Lcom/linkedin/android/lixclient/GuestLixManager;
```


<a id="fe88f4236acce4aa"></a>

## pagesLixManager

DEX: `classes4.dex`. Return: `com.linkedin.android.lixclient.PagesLixManager`.

```text
Lcom/linkedin/android/infra/modules/LixModule$Fakeable;->pagesLixManager(Landroid/content/Context;Ljava/util/concurrent/ScheduledExecutorService;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/litrackinglib/metric/Tracker;)Lcom/linkedin/android/lixclient/PagesLixManager;
```


<a id="b0a7631b106ff219"></a>

## imageloaderNetworkClient

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.NetworkClient`.

```text
Lcom/linkedin/android/infra/modules/NetworkingModule$Fakeable;->imageloaderNetworkClient(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;Lcom/linkedin/android/networking/postloginchallenge/PostLoginChallengeListener;Ljava/util/concurrent/ExecutorService;)Lcom/linkedin/android/networking/NetworkClient;
```


<a id="882eec0f7657f346"></a>

## networkClient

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.NetworkClient`.

```text
Lcom/linkedin/android/infra/modules/NetworkingModule$Fakeable;->networkClient(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;Lcom/linkedin/android/networking/debug/disruption/DisruptionHandler;Lcom/linkedin/android/networking/postloginchallenge/PostLoginChallengeListener;Ljava/util/concurrent/ExecutorService;Lcom/linkedin/android/lixclient/PersistentLixStorage;)Lcom/linkedin/android/networking/NetworkClient;
```


<a id="2fafd10d4243ac87"></a>

## networkEngine

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.interfaces.NetworkEngine`.

```text
Lcom/linkedin/android/infra/modules/NetworkingModule$Fakeable;->networkEngine(Landroid/content/Context;Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/infra/network/AppNetworkingConfig;Lcom/linkedin/android/lixclient/PersistentLixStorage;)Lcom/linkedin/android/networking/interfaces/NetworkEngine;
```

Path/URL literals (presence does not prove endpoint use): `/li/track`.

<a id="b080f5dcf294e9ec"></a>

## nonLinkedInNetworkClient

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.NetworkClient`.

```text
Lcom/linkedin/android/infra/modules/NetworkingModule$Fakeable;->nonLinkedInNetworkClient(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Ljava/util/concurrent/ExecutorService;)Lcom/linkedin/android/networking/NetworkClient;
```


<a id="dbd7c73dfebba9d4"></a>

## trackingNetworkClient

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.NetworkClient`.

```text
Lcom/linkedin/android/infra/modules/NetworkingModule$Fakeable;->trackingNetworkClient(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;Lcom/linkedin/android/networking/postloginchallenge/PostLoginChallengeListener;Ljava/util/concurrent/ExecutorService;)Lcom/linkedin/android/networking/NetworkClient;
```


<a id="460f4fea7978088b"></a>

## connectionMonitor

DEX: `classes.dex`. Return: `com.linkedin.android.networking.connectivity.ConnectionMonitor`.

```text
Lcom/linkedin/android/infra/modules/NetworkingModule;->connectionMonitor(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;)Lcom/linkedin/android/networking/connectivity/ConnectionMonitor;
```


<a id="669e936aa4cfa802"></a>

## longPollNetworkClient

DEX: `classes.dex`. Return: `com.linkedin.android.networking.LongPollStreamNetworkClient`.

```text
Lcom/linkedin/android/infra/modules/NetworkingModule;->longPollNetworkClient(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;)Lcom/linkedin/android/networking/LongPollStreamNetworkClient;
```


<a id="c105c36391623d7e"></a>

## provideTrackingTransportConfig

DEX: `classes.dex`. Return: `com.linkedin.android.litrackinglib.TrackingTransportConfig`.

```text
Lcom/linkedin/android/infra/modules/NetworkingModule;->provideTrackingTransportConfig(Lcom/linkedin/android/infra/network/AppNetworkingConfig;)Lcom/linkedin/android/litrackinglib/TrackingTransportConfig;
```

Path/URL literals (presence does not prove endpoint use): `https://qprod.www.linkedin.com`, `https://www.linkedin.com`.

<a id="cde6fc19e723c065"></a>

## provideMetricsSensor

DEX: `classes4.dex`. Return: `com.linkedin.android.tracking.sensor.MetricsSensor`.

```text
Lcom/linkedin/android/infra/modules/TrackingModule$Fakeable;->provideMetricsSensor(Lcom/linkedin/android/infra/app/BaseApplication;Lcom/linkedin/android/infra/network/AppNetworkingConfig;Lcom/linkedin/android/tracking/v2/network/LiTrackingNetworkStack;Lcom/linkedin/android/lixclient/PersistentLixStorage;Ldagger/Lazy;)Lcom/linkedin/android/tracking/sensor/MetricsSensor;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="a0ac839e7a0349aa"></a>

## metricSensorNetworkStack

DEX: `classes4.dex`. Return: `com.linkedin.android.tracking.v2.network.LiTrackingNetworkStack`.

```text
Lcom/linkedin/android/infra/modules/TrackingModule;->metricSensorNetworkStack(Landroid/content/Context;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;)Lcom/linkedin/android/tracking/v2/network/LiTrackingNetworkStack;
```


<a id="0cf5fc8987ff65bc"></a>

## trackingNetworkStack

DEX: `classes4.dex`. Return: `com.linkedin.android.tracking.v2.network.LiTrackingNetworkStack`.

```text
Lcom/linkedin/android/infra/modules/TrackingModule;->trackingNetworkStack(Landroid/content/Context;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/infra/tracking/TrackingNetworkResponseManager;)Lcom/linkedin/android/tracking/v2/network/LiTrackingNetworkStack;
```


<a id="2c0cf759d7a3cab1"></a>

## onCreate

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/navigation/MainActivity;->onCreate(Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `/psettings/policy`, `https://www.linkedin.com`.

<a id="4338c3fcca3e149b"></a>

## startEarlyScreenRequest

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/navigation/MainActivity;->startEarlyScreenRequest(ILandroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/SduiEarlyScreenRequestKey;`. See the model inventory for field types.

<a id="40ee8edf7a98f9b8"></a>

## openPasswordResetUrl

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/network/Auth;->openPasswordResetUrl(Landroid/app/Activity;Ljava/lang/String;Lcom/linkedin/android/liauthlib/common/LiAuthResponse$AuthListener;)V
```


<a id="8cdc0eee840b3e4b"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/network/BaseHttpRequest;-><init>(ILjava/lang/String;Lcom/linkedin/android/networking/interfaces/ResponseListener;Lcom/linkedin/android/networking/interfaces/RequestDelegate;ZJJ)V
```

Central routes: `LAUNCH_ALERT`.
Path/URL literals (presence does not prove endpoint use): `/voyager/api/`.

<a id="cafdf529287a6d02"></a>

## handleStatusCode

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/network/ForbiddenImagesStatusCodeHandler;->handleStatusCode(ILcom/linkedin/android/networking/request/AbstractRequest;Lcom/linkedin/android/networking/interfaces/RawResponse;[B)V
```


<a id="c1c6dcce49feae7f"></a>

## handleStatusCode

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/network/ForbiddenStatusCodeHandler;->handleStatusCode(ILcom/linkedin/android/networking/request/AbstractRequest;Lcom/linkedin/android/networking/interfaces/RawResponse;[B)V
```


<a id="a52d567a73f89ca7"></a>

## intercept

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/android/infra/network/IntegrityTokenInterceptor;->intercept(Landroidx/media3/common/util/GlProgram;)Lcom/linkedin/android/networking/interfaces/RawResponse;
```

Path/URL literals (presence does not prove endpoint use): `/signup/api/createAccount`.

<a id="3dd8a3163ab2f986"></a>

## intercept

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.interfaces.RawResponse`.

```text
Lcom/linkedin/android/infra/network/NetworkClientConfigurator$1;->intercept(Landroidx/media3/common/util/GlProgram;)Lcom/linkedin/android/networking/interfaces/RawResponse;
```

Path/URL literals (presence does not prove endpoint use): `/checkpoint/challenge`.

<a id="adf18f751a27fd0d"></a>

## configure

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/network/NetworkClientConfigurator;->configure(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/infra/network/UnauthorizedStatusCodeHandler;Lcom/linkedin/android/infra/network/ForbiddenStatusCodeHandler;Lcom/linkedin/android/infra/networking/VoyagerNetworkRequestLogger;)V
```


<a id="f3c0397c403771a9"></a>

## getAbsoluteRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/infra/network/RealtimeRequestFactory;->getAbsoluteRequest(ILjava/lang/String;Lcom/linkedin/android/networking/interfaces/ResponseListener;Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/RequestDelegate;)Lcom/linkedin/android/networking/request/AbstractRequest;
```


<a id="31db1d5aff1349f4"></a>

## getRelativeRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/infra/network/RealtimeRequestFactory;->getRelativeRequest(ILjava/lang/String;Lcom/linkedin/android/networking/interfaces/ResponseListener;Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/RequestDelegate;)Lcom/linkedin/android/networking/request/AbstractRequest;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin-ei.com`, `https://www.linkedin.com`.

<a id="1200c3fe370e284d"></a>

## handleStatusCode

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/network/UnauthorizedStatusCodeHandler;->handleStatusCode(ILcom/linkedin/android/networking/request/AbstractRequest;Lcom/linkedin/android/networking/interfaces/RawResponse;[B)V
```


<a id="c67ffd57059a9412"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/network/VoyagerNetworkDataStore;-><init>(Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Landroid/content/Context;Lcom/linkedin/android/datamanager/DataRequestBodyFactory;Lcom/linkedin/android/datamanager/DataResponseParserFactory;Z)V
```


<a id="4f274f5fe810e3dd"></a>

## createBodyRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/infra/network/VoyagerNetworkDataStore;->createBodyRequest(ILjava/lang/String;ZLjava/util/Map;Lcom/linkedin/data/lite/RecordTemplate;Lcom/linkedin/android/infra/tos/ToSHttpNetwork;)Lcom/linkedin/android/networking/request/AbstractRequest;
```

Path/URL literals (presence does not prove endpoint use): `/voyager/api/`.

<a id="4e2bc01a6a7e1bc7"></a>

## createNetworkRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/infra/network/VoyagerNetworkDataStore;->createNetworkRequest(ILjava/lang/String;ZLcom/linkedin/android/infra/tos/ToSHttpNetwork;Landroid/content/Context;Lcom/linkedin/android/networking/request/RequestDelegateBuilder;)Lcom/linkedin/android/networking/request/AbstractRequest;
```


<a id="625ef3312a3ba12e"></a>

## dispatchNetworkRequest

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/network/VoyagerNetworkDataStore;->dispatchNetworkRequest(Lcom/linkedin/android/datamanager/DataRequest;Lcom/linkedin/android/networking/request/AbstractRequest;)V
```


<a id="6a5bcc996c1064b5"></a>

## getTunnelRequestIfPossible

DEX: `classes3.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/infra/network/VoyagerNetworkDataStore;->getTunnelRequestIfPossible(Lcom/linkedin/android/datamanager/DataRequest;Lcom/linkedin/android/networking/request/AbstractRequest;)Lcom/linkedin/android/networking/request/AbstractRequest;
```


<a id="76a46aab5ec409f7"></a>

## getAbsoluteRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/infra/network/VoyagerRequestFactory;->getAbsoluteRequest(ILjava/lang/String;Lcom/linkedin/android/networking/interfaces/ResponseListener;Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/RequestDelegate;)Lcom/linkedin/android/networking/request/AbstractRequest;
```

Path/URL literals (presence does not prove endpoint use): `/li/track`.

<a id="95a25e161f6bd750"></a>

## getReadTimeout

DEX: `classes4.dex`. Return: `long`.

```text
Lcom/linkedin/android/infra/network/VoyagerRequestFactory;->getReadTimeout(ILcom/linkedin/android/networking/interfaces/RequestDelegate;)J
```


<a id="6f7fd8a3f77dca4d"></a>

## getRelativeRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.request.AbstractRequest`.

```text
Lcom/linkedin/android/infra/network/VoyagerRequestFactory;->getRelativeRequest(ILjava/lang/String;Lcom/linkedin/android/networking/interfaces/ResponseListener;Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/RequestDelegate;)Lcom/linkedin/android/networking/request/AbstractRequest;
```


<a id="71d07d33221cbe3d"></a>

## getCookiePolicy

DEX: `classes4.dex`. Return: `java.util.HashMap`.

```text
Lcom/linkedin/android/infra/networking/CookiePolicyUtil;->getCookiePolicy()Ljava/util/HashMap;
```


<a id="c6b2f86d598dad83"></a>

## onFailureResponse

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/networking/VoyagerNetworkRequestLogger;->onFailureResponse(Lcom/linkedin/android/networking/request/AbstractRequest;Lcom/linkedin/android/networking/interfaces/RawResponse;Lcom/linkedin/android/networking/NetworkRequestException;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="550edf3d6a6b5fd0"></a>

## ensurePages

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/BaseStreamingPagedResource$DataManagerBackedStreamingPagedList;->ensurePages(I)V
```

Model declarations: `Lcom/linkedin/android/infra/paging/BaseStreamingPagedResource$DataManagerBackedStreamingPagedList;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="955d32d78793177c"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource$Builder$special$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="ed0cfe7f2a43a7bc"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource$Builder;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/paging/PagedConfig;Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource$RequestConfigProvider;Lkotlin/coroutines/CoroutineContext;Lkotlinx/coroutines/CoroutineScope;)V
```


<a id="b6002aa940048609"></a>

## build

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.paging.DataManagerBackedFlowPagedResource`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource$Builder;->build()Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource;
```


<a id="47a6d4041ab8bd62"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource$FlowPagedList$onPage$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="04be1806a2856b1a"></a>

## onPage$1

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource$FlowPagedList;->onPage$1(I)V
```

Model declarations: `Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResourceBase$NonCachedPagedList;`. See the model inventory for field types.

<a id="4c2b58d5877b1499"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/paging/PagedConfig;Lcom/linkedin/android/infra/paging/DataManagerBackedFlowPagedResource$RequestConfigProvider;Lcom/linkedin/android/infra/paging/LoadMorePredicate;Lcom/linkedin/android/infra/paging/ModelIdProvider;Lcom/linkedin/android/infra/paging/ModelFilter;Lcom/linkedin/android/infra/paging/NextStartProvider;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/architecture/rumtrack/RumContext;Lcom/linkedin/android/datamanager/requestextra/RequestExtras;ZZLkotlinx/coroutines/flow/Flow;Lkotlin/coroutines/CoroutineContext;Lkotlinx/coroutines/CoroutineScope;)V
```


<a id="e200dc0f1018f5b7"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource$1;-><init>(Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;)V
```


<a id="cbb7414758fa53df"></a>

## getDataManagerRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Model declarations: `Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource$1;`. See the model inventory for field types.

<a id="1479e363468bc2bb"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource$Builder;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/rumclient/RUMClient;Landroidx/media3/ui/PlayerControlView$$ExternalSyntheticLambda0;Lcom/linkedin/android/infra/threading/ReentrantExecutor;Lcom/linkedin/android/infra/paging/PagedConfig;Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource$RequestProvider;)V
```


<a id="d202c07cde0b0caf"></a>

## build$1

DEX: `classes3.dex`. Return: `com.linkedin.android.infra.paging.DataManagerBackedGraphQLStreamingPagedResource`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource$Builder;->build$1()Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource;
```


<a id="582e5e072e2d2246"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/rumclient/RUMClient;Lcom/linkedin/android/infra/paging/PagedConfig;Ljava/util/concurrent/Executor;Lcom/linkedin/android/infra/threading/ReentrantExecutor;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;ILcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource$RequestProvider;Lcom/linkedin/android/infra/paging/PaginationRumSessionIdProvider;Lcom/linkedin/android/infra/paging/LoadMorePredicate;Lcom/linkedin/android/infra/sdui/actions/PrefetchScreensActionHandler$$ExternalSyntheticLambda1;Lcom/linkedin/android/infra/paging/ModelFilter;Lcom/linkedin/android/feed/framework/repo/updates/UpdatesRepository$$ExternalSyntheticLambda0;Lcom/linkedin/android/architecture/rumtrack/RumContext;Lcom/linkedin/android/datamanager/requestextra/RequestExtras;ZZZZ)V
```


<a id="f811a95a81993273"></a>

## fetchDataFromPosition

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedGraphQLStreamingPagedResource;->fetchDataFromPosition(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata;`. See the model inventory for field types.

<a id="edcea5954a885c0e"></a>

## onPage$1

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedLiveDataPagedResource$LiveDataPagedList;->onPage$1(I)V
```

Model declarations: `Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResourceBase$NonCachedPagedList;`. See the model inventory for field types.

<a id="5eb6ab740cbf3922"></a>

## build$1

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.paging.DataManagerBackedPagedResource`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResource$Builder;->build$1()Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResource;
```


<a id="3fda761659c168e6"></a>

## build

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.paging.DataManagerBackedPagedResource`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResource$Builder;->build()Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResource;
```


<a id="c70bca33a91eec15"></a>

## createFirstPageLiveData

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResource$Builder;->createFirstPageLiveData(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="73f9a59b76fd699d"></a>

## setFirstPage

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResource$Builder;->setFirstPage(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;)V
```


<a id="9a2fdf0f985de30e"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResource;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/paging/PagedConfig;Lcom/linkedin/android/infra/paging/RequestProviderBase;Lcom/linkedin/android/infra/paging/LoadMorePredicate;Lcom/linkedin/android/infra/paging/ModelIdProvider;Lcom/linkedin/android/infra/paging/ModelFilter;Lcom/linkedin/android/infra/paging/PaginationRumSessionIdProvider;Lcom/linkedin/android/infra/paging/NextStartProvider;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/architecture/rumtrack/RumContext;Lcom/linkedin/android/datamanager/requestextra/RequestExtras;ZZLandroidx/lifecycle/LiveData;I)V
```


<a id="d064af1d06f0898e"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerBackedPagedResourceBase$Builder;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/paging/PagedConfig;)V
```


<a id="9ef4d281bcf98cc8"></a>

## onActive

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/DataManagerPagingResource$1;->onActive()V
```


<a id="ffaada3689b60687"></a>

## loadFirstPage

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.paging.DataManagerPagingResource$1`.

```text
Lcom/linkedin/android/infra/paging/DataManagerPagingResource;->loadFirstPage(I)Lcom/linkedin/android/infra/paging/DataManagerPagingResource$1;
```


<a id="c54b36067686933b"></a>

## loadRange

DEX: `classes4.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/infra/paging/DataManagerPagingResource;->loadRange(IILcom/linkedin/data/lite/DataTemplate;)Landroidx/lifecycle/MutableLiveData;
```


<a id="94b937752635909a"></a>

## onFirstActive

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/paging/PagingListGenerator$asLiveData$1;->onFirstActive()V
```


<a id="851b9c3e89881e68"></a>

## networkRequestDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/performance/RUMListener;->networkRequestDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;JJJLjava/lang/String;)V
```


<a id="3fba6ff12cb25bee"></a>

## networkRequestDidEnd

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/performance/RUMListener;->networkRequestDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;JJLjava/lang/String;)V
```


<a id="b648e4e8662b9fc7"></a>

## networkRequestWillStart

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/performance/RUMListener;->networkRequestWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="72d5ca25fa112f89"></a>

## onDataResponseReceived

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/performance/RUMListener;->onDataResponseReceived(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```


<a id="d029020fae8af8c6"></a>

## setFabricId

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/performance/RUMListener;->setFabricId(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;Ljava/lang/String;)V
```


<a id="490410cece206084"></a>

## setPopId

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/performance/RUMListener;->setPopId(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;Ljava/lang/String;)V
```


<a id="ff48295959dfb8b8"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/presenter/LiveDataFollower$inputs$2;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `companyUrn` | `companyIdToDashUrn(register:v3)` | Unknown |
| `landingPageId` | `register:v1` | Unknown |
| `companyUrn` | `companyIdToDashUrn(register:v3)` | Unknown |

Central routes: `GROWTH_ONBOARDING_HANDLES_DASH`.
Persisted queries: `voyagerOrganizationDashCompanies.879f68513358de1bdff403b4ea20d1db`, `voyagerOrganizationDashLandingPageContents.cb5ff8c858b186df5ae7a1ce16ebe496`.
Response fields: `organizationDashCompaniesById`, `organizationDashLandingPageContentsByFindByIdAndCompany`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/UrlViewingBehavior;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingValidationResults;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobValidationInlineFeedback;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageUpsertResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/OnboardingUserAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/landingPage/LandingPageContent;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/service-marketplace/provider/requests`.

<a id="7ebac65555b78426"></a>

## logSduiRequestStatus

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/qaagent/QaAgentLogger;->logSduiRequestStatus(ZLjava/lang/String;Ljava/lang/String;ILjava/util/Map;)V
```


<a id="20dda638962381fc"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/NetworkConnectivityProviderImpl$special$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="25e42ac1701e249f"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/RealtimeConnectivityProviderImpl$special$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="64612e91e5cf61f4"></a>

## restUri

DEX: `classes4.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/infra/sdui/SduiNetworkConfig;->restUri(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Z)Landroid/net/Uri;
```

Path/URL literals (presence does not prove endpoint use): `https://qprod.www.linkedin.com/`.

<a id="d027053969f400ba"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/actions/TriggerQualtricsSurveyActionHandler$verifyAndNavigateToQualtricsFragments$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="f1adc39ca9f5f9c6"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/actions/media/GetActiveMediaUploadsActionHandler$getActiveMediaUploads$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.

<a id="920c301996800f11"></a>

## access$removeActiveUploadAsync

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/actions/media/SduiMediaUploaderImpl;->access$removeActiveUploadAsync(Lcom/linkedin/android/infra/sdui/actions/media/SduiMediaUploaderImpl;Ljava/lang/String;)V
```


<a id="915bd3b65cf07c93"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/A11yDialogKt$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/careers/nba/NextBestActionsViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionComponentTheme;`, `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.

<a id="8ee84f1db490ed42"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/CardKt$$ExternalSyntheticLambda2;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/sdui/viewdata/layout/BackFillingColumnViewData;`. See the model inventory for field types.

<a id="f16f3ddb8aada86c"></a>

## invokeSuspend

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/CarouselKt$setupPagerState$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="d88f5605354cb1aa"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/LazyColumnItemsKt$$ExternalSyntheticLambda6;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="711ad2f86028ccaf"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/LazyColumnItemsKt$LazyColumnItems$1$2$1$1$invokeSuspend$$inlined$filter$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="cbaf214a5cfd5904"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/LazyColumnItemsKt$rememberReverseAnchorToTopModifier$1$1$invokeSuspend$$inlined$filterIsInstance$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="9cbea352d55af24d"></a>

## KeepInitialTopPosition

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/LazyColumnItemsKt;->KeepInitialTopPosition(Landroidx/compose/foundation/lazy/LazyListState;ZLandroidx/compose/runtime/Composer;I)V
```


<a id="ffe231d889690677"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/LazyRowItemsKt$$ExternalSyntheticLambda5;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.

<a id="92404bb5d215f6ef"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/NavItemKt$$ExternalSyntheticLambda6;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/hiring/dashboard/JobOwnerViewTopCardFeature;`, `Lcom/linkedin/android/hiring/jobcreate/JobFormInlineFeedbackModel;`, `Lcom/linkedin/android/hiring/onestepposting/JobPostingEligibility;`, `Lcom/linkedin/android/hiring/opento/ManageHiringOpportunitiesJobItemPresenter;`, `Lcom/linkedin/android/hiring/shared/HiringPhotoFrameVisibilityViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/AdaptiveTabSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/MySettings$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/InlineFeedbackViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobPostingFlowEligibility;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OpenToHiringPhotoFrameResponse;`, `Lcom/linkedin/sdui/viewdata/text/TextModelViewData;`, `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/opportunities/hiring-opportunities/view/?profileUrn=`, `https://www.linkedin.com/in/`.

<a id="47af6204f5f91a6e"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/components/TextEditorKt$TextEditor$8$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="d78f4a43ad427d10"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/TextEditorKt$TextEditor$8$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `slug` | `field:Lcom/linkedin/android/infra/sdui/components/TextEditorKt$TextEditor$8$1;->$cursorRect$delegate Ljava/lang/Object;` | Unknown |
| `trackingCode` | `register:v7` | Unknown |

Persisted queries: `voyagerLearningDashLearningCourses.1b96d1945f24bbf0a53738b492553e8a`.
Response fields: `learningDashLearningCoursesBySlug`.
Model declarations: `Lcom/linkedin/android/learning/WatchpadInitializationRequestData;`, `Lcom/linkedin/android/media/ingester/worker/UploadWorker;`, `Lcom/linkedin/android/messenger/data/model/ConversationParam;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourse;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/mediauploader/MediaUploadMetadata;`, `Lcom/linkedin/android/pegasus/gen/mediauploader/PartUploadRequest;`. See the model inventory for field types.

<a id="2fc93b40e57826f8"></a>

## shouldOverrideUrlLoading

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/components/games/SecureWebViewClient;->shouldOverrideUrlLoading(Landroid/webkit/WebView;Landroid/webkit/WebResourceRequest;)Z
```

Path/URL literals (presence does not prove endpoint use): `https://`.

<a id="aef971ef6f87c3b2"></a>

## ImageAsset-flo8M7A

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/image/ImageAssetKt;->ImageAsset-flo8M7A(Lcom/linkedin/sdui/viewdata/image/ImageAssetViewData;Landroidx/compose/ui/Modifier;Ljava/lang/String;Landroidx/compose/ui/graphics/Color;Ljava/lang/Integer;Ljava/lang/Integer;ZLandroidx/compose/runtime/Composer;II)V
```

Model declarations: `Lcom/linkedin/sdui/viewdata/image/ImageAssetViewData;`, `Lproto/sdui/components/core/image/ImageScalingType;`. See the model inventory for field types.

<a id="23fc48ecd8884d2a"></a>

## access$loadCues

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/media/CaptionsFormKt;->access$loadCues(Lcom/linkedin/sdui/viewdata/media/CaptionsFormViewData;Lcom/linkedin/android/infra/sdui/components/video/VideoPlayerManager;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="dad7d26c85a634f8"></a>

## BusinessCardCanvasBody

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/moonshots/businesscard/BusinessCardCanvasKt;->BusinessCardCanvasBody(Ljava/lang/String;ZLkotlinx/collections/immutable/ImmutableList;ZZLjava/lang/Object;Lkotlin/jvm/functions/Function4;Lcom/linkedin/android/infra/sdui/components/moonshots/businesscard/BusinessCardFaceContentParams;Ljava/lang/String;Ljava/lang/String;Lkotlinx/collections/immutable/ImmutableList;ZLcom/linkedin/sdui/viewdata/text/TextModelViewData;Ljava/lang/String;Lkotlinx/collections/immutable/ImmutableList;Lkotlin/jvm/functions/Function0;Lcom/linkedin/android/infra/sdui/coroutines/CoroutineContexts;ZLkotlin/jvm/functions/Function1;Landroidx/compose/ui/Modifier;ZLandroidx/compose/runtime/Composer;I)V
```


<a id="89667254c6d5f8ae"></a>

## BusinessCardComposeSurface

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/moonshots/businesscard/BusinessCardCanvasKt;->BusinessCardComposeSurface(Lkotlinx/collections/immutable/ImmutableList;ZLjava/lang/String;ZZZLcom/linkedin/android/infra/sdui/components/moonshots/businesscard/CardQuaternion;Lcom/linkedin/android/infra/sdui/components/moonshots/businesscard/BusinessCardMotionState;Lcom/linkedin/android/infra/sdui/viewmodel/moonshots/businesscard/BusinessCardFaceRequest;FZLkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function0;Lkotlin/jvm/functions/Function0;Landroidx/compose/runtime/internal/ComposableLambdaImpl;Landroidx/compose/runtime/internal/ComposableLambdaImpl;Landroidx/compose/runtime/Composer;II)V
```


<a id="b73cd94da29bb649"></a>

## writeSignatureMediaFile

DEX: `classes4.dex`. Return: `proto.sdui.media.MediaFile`.

```text
Lcom/linkedin/android/infra/sdui/components/moonshots/signature/BusinessCardSignatureCanvasKt;->writeSignatureMediaFile(Landroid/graphics/Bitmap;Ljava/io/File;)Lproto/sdui/media/MediaFile;
```


<a id="9301beca426be2ff"></a>

## SignatureDrawingCanvas

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/moonshots/signature/SignatureRenderCacheKt;->SignatureDrawingCanvas(Lcom/linkedin/android/infra/sdui/components/moonshots/signature/SignatureDrawingState;Ljava/lang/String;Landroidx/compose/ui/Modifier;Landroidx/compose/runtime/Composer;I)V
```


<a id="94e438472924b3e1"></a>

## Tabs

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/tabs/TabsKt;->Tabs(Lcom/linkedin/sdui/viewdata/tabs/TabsViewData;Landroidx/compose/ui/Modifier;Landroidx/compose/runtime/Composer;I)V
```

Model declarations: `Lcom/linkedin/sdui/viewdata/tabs/TabsViewData;`, `Lproto/sdui/components/core/tabs/TabsWidth;`. See the model inventory for field types.

<a id="013f70605f92897f"></a>

## GuardTextExpansion

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/text/expandableText/TextExpansionGuardKt;->GuardTextExpansion(Lcom/linkedin/sdui/viewdata/SduiComponentViewData;Lcom/linkedin/sdui/viewdata/text/TextBlockViewData;Landroidx/compose/runtime/internal/ComposableLambdaImpl;Landroidx/compose/runtime/Composer;I)V
```


<a id="0c3af7b02e30d563"></a>

## RichTextEditor

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/textedit/RichTextEditorKt;->RichTextEditor(Lcom/linkedin/sdui/viewdata/textedit/RichTextEditorViewData;Landroidx/compose/ui/Modifier;Lcom/linkedin/sdui/viewdata/textedit/MentionsConfig;Landroidx/compose/runtime/Composer;II)V
```


<a id="b2adaa8fa8e31c9a"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/components/thirdpartyintegrations/ReCaptchaKt$LoadUrl$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/components/thirdpartyintegrations/ReCaptchaKt$LoadUrl$1$1;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://`.

<a id="9c67ebb87ab44a8f"></a>

## ReCaptcha

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/thirdpartyintegrations/ReCaptchaKt;->ReCaptcha(Lcom/linkedin/sdui/viewdata/thirdpartyintegrations/ReCaptchaViewData;Landroidx/compose/ui/Modifier;Landroidx/compose/runtime/Composer;I)V
```

Model declarations: `Lcom/linkedin/sdui/viewdata/thirdpartyintegrations/ReCaptchaViewData;`. See the model inventory for field types.

<a id="dbd485c76a0cb9a1"></a>

## shouldOverrideUrlLoading

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/components/thirdpartyintegrations/SecureWebViewClient;->shouldOverrideUrlLoading(Landroid/webkit/WebView;Landroid/webkit/WebResourceRequest;)Z
```

Path/URL literals (presence does not prove endpoint use): `https://`.

<a id="d766454491fb270b"></a>

## VideoSingleContent

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/components/video/VideoSingleKt;->VideoSingleContent(Lcom/linkedin/sdui/viewdata/video/VideoSingleViewData;Landroidx/compose/ui/Modifier;ZLandroidx/compose/runtime/Composer;I)V
```

Model declarations: `Lcom/linkedin/sdui/viewdata/video/VideoSingleViewData;`. See the model inventory for field types.

<a id="dd1986ab1ad00b11"></a>

## provideShowOneClickCheckoutActionMappingInfo

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.actions.ActionHandlerInfo`.

```text
Lcom/linkedin/android/infra/sdui/dagger/FlagshipInfraActionMappingInfoModule;->provideShowOneClickCheckoutActionMappingInfo(Ldagger/Lazy;Lcom/linkedin/android/infra/navigation/NavigationController;)Lcom/linkedin/android/infra/sdui/actions/ActionHandlerInfo;
```


<a id="7956326862e9198d"></a>

## documentPlayerPool

DEX: `classes4.dex`. Return: `com.linkedin.android.documentviewer.compose.DocumentPlayerPool`.

```text
Lcom/linkedin/android/infra/sdui/dagger/FlagshipSduiApplicationModule;->documentPlayerPool(Landroid/content/Context;Lcom/linkedin/android/networking/NetworkClient;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/lix/LixHelper;)Lcom/linkedin/android/documentviewer/compose/DocumentPlayerPool;
```


<a id="35a3e0a3cea8a0e9"></a>

## sduiEnvoyRouter

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.network.SduiEnvoyRouter`.

```text
Lcom/linkedin/android/infra/sdui/dagger/FlagshipSduiNetworkModule;->sduiEnvoyRouter(Lcom/linkedin/android/infra/sdui/lix/SduiLixHelper;Lcom/linkedin/android/litrackinglib/metric/Tracker;Ljava/util/Set;)Lcom/linkedin/android/infra/sdui/network/SduiEnvoyRouter;
```


<a id="809cdcdf34b77c8d"></a>

## sduiRequestFactory

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.network.SduiRequestFactory`.

```text
Lcom/linkedin/android/infra/sdui/dagger/FlagshipSduiNetworkModule;->sduiRequestFactory(Lcom/linkedin/android/infra/sdui/SduiNetworkConfig;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/infra/sdui/network/SduiEnvoyRouter;Lcom/linkedin/android/infra/sdui/lix/SduiLixHelper;)Lcom/linkedin/android/infra/sdui/network/SduiRequestFactory;
```


<a id="9929cbd480a1593b"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/dagger/InfraActionMappingInfoModule$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/AdaptiveTabSetting;`, `Lcom/linkedin/sdui/ThirdPartyShareAppInfo;`, `Lcom/linkedin/sdui/viewdata/action/NavigateToDestinationActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/PlayHapticActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/ServerRequestActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/ShareViewData;`, `Lcom/linkedin/sdui/viewdata/action/StoreTypeaheadCacheActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/media/UploadMediaActionViewData;`, `Lproto/sdui/StateUpdate$Source;`, `Lproto/sdui/actions/core/ThirdPartyShareApp;`. See the model inventory for field types.

<a id="99ed2b2ccae62d6a"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/dagger/InfraActionMappingInfoModule$$ExternalSyntheticLambda3;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/sdui/viewdata/action/AsyncReplaceActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/RemoveFromStringListActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/realtimecommunication/RealtimeCommunicationSessionActionViewData;`, `Lproto/sdui/StateUpdate$Source;`, `Lproto/sdui/actions/realtimecommunication/RealtimeCommunicationAudioInputState;`. See the model inventory for field types.

<a id="c6bbf0704368c51a"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/dagger/InfraActionMappingInfoModule$$ExternalSyntheticLambda6;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/viewmodel/PaginationInfo;`, `Lcom/linkedin/sdui/viewdata/ResetPaginationActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/AddToStringListActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/AnimateUiActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/PrefetchScreenViewData;`, `Lcom/linkedin/sdui/viewdata/action/RemoveAtStringListActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/SyncReplaceActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/UpdateAtStringListActionViewData;`, `Lcom/linkedin/sdui/viewdata/action/UpdateBadgeAction;`, `Lcom/linkedin/sdui/viewdata/action/media/AddMediaToListActonViewData;`, `Lcom/linkedin/sdui/viewdata/action/media/ReplaceMediaAtIndexActionViewData;`, `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.

<a id="2a23a4cbbb1c6af9"></a>

## mediaIngester

DEX: `classes4.dex`. Return: `com.linkedin.android.media.ingester2.MediaIngester`.

```text
Lcom/linkedin/android/infra/sdui/dagger/SduiApplicationModule$Fakeable;->mediaIngester(Landroid/content/Context;Lcom/linkedin/android/networking/AppConfig;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;Lcom/linkedin/android/networking/interfaces/RequestFactory;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/media/ingester2/MediaIngesterConfig;)Lcom/linkedin/android/media/ingester2/MediaIngester;
```


<a id="14cc3f16a5e68594"></a>

## sduiRepository

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.SduiRepository`.

```text
Lcom/linkedin/android/infra/sdui/dagger/SduiApplicationModule$Fakeable;->sduiRepository(Lcom/linkedin/android/infra/sdui/network/StateHandler;Lcom/linkedin/sdui/transformer/state/CollectionStateManager;Lcom/linkedin/android/infra/sdui/SduiNetworkConfig;Lcom/linkedin/android/infra/sdui/network/SduiRequestFactory;Lcom/linkedin/android/infra/sdui/network/SduiNetworkClient;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/rumclient/RUMClient;Lcom/linkedin/android/tracer/resourceload/NetworkResourceErrorClassifier;Lcom/linkedin/android/tracer/resourceload/ResourceLoadTracer;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/infra/crashreporter/CrashReporter;Lcom/linkedin/android/infra/sdui/network/ClientInfoUtil;Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;Lcom/linkedin/android/infra/sdui/repo/StateEvaluator;Lcom/linkedin/android/infra/sdui/network/InternetConnectionMonitor;Lcom/linkedin/android/infra/sdui/tracking/PageInstanceRegistry;Lcom/linkedin/android/infra/sdui/tracking/SduiPerfTrackingHandler;Lcom/linkedin/android/infra/sdui/tracking/SduiOtelTracer;Lcom/linkedin/android/infra/sdui/lix/SduiLixHelper;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/sdui/network/RealtimeRequestHandler;Lcom/linkedin/android/infra/sdui/repo/PemUtil;Lcom/linkedin/android/infra/sdui/repo/SduiRawTemplateStore;Landroid/os/Handler;Lcom/linkedin/android/infra/sdui/repo/SduiEarlyScreenRequestSlot;)Lcom/linkedin/android/infra/sdui/repo/SduiRepository;
```


<a id="8d62143baf8b48ab"></a>

## collectionStateManagerImpl

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.state.CollectionStateManagerImpl`.

```text
Lcom/linkedin/android/infra/sdui/dagger/SduiApplicationModule;->collectionStateManagerImpl(Lcom/linkedin/android/infra/sdui/lix/SduiLixHelper;Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;Ldagger/Lazy;Lcom/linkedin/android/infra/sdui/repo/InMemoryCollectionStore;Lcom/linkedin/android/infra/crashreporter/CrashReporter;Lcom/linkedin/android/infra/sdui/action/CollectionActionDebugRecorder;Lcom/linkedin/sdui/transformer/impl/template/ComponentSemanticKeyResolver;)Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl;
```


<a id="84cd997681240096"></a>

## diskBackedSduiTemplateStore

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.DiskBackedSduiTemplateStore`.

```text
Lcom/linkedin/android/infra/sdui/dagger/SduiApplicationModule;->diskBackedSduiTemplateStore(Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;Ldagger/Lazy;Lcom/linkedin/android/infra/sdui/coroutines/CoroutineContexts;)Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;
```


<a id="9c828485ff05473d"></a>

## inMemorySduiRawTemplateStore

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.InMemorySduiRawTemplateStore`.

```text
Lcom/linkedin/android/infra/sdui/dagger/SduiApplicationModule;->inMemorySduiRawTemplateStore()Lcom/linkedin/android/infra/sdui/repo/InMemorySduiRawTemplateStore;
```


<a id="ff87f4a8ca6ac0bd"></a>

## inMemorySduiTemplateStore

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.InMemorySduiTemplateStore`.

```text
Lcom/linkedin/android/infra/sdui/dagger/SduiApplicationModule;->inMemorySduiTemplateStore(Lcom/linkedin/android/infra/sdui/repo/InMemorySduiRawTemplateStore;)Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;
```


<a id="50a89a6061215d22"></a>

## clientInfoUtil

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.network.ClientInfoUtil`.

```text
Lcom/linkedin/android/infra/sdui/dagger/SduiNetworkModule;->clientInfoUtil(Landroid/content/Context;Lcom/linkedin/android/networking/AppConfig;Ljava/lang/String;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;Lcom/linkedin/android/infra/shared/ThemeMVPManager;Ljava/util/concurrent/ExecutorService;)Lcom/linkedin/android/infra/sdui/network/ClientInfoUtil;
```


<a id="85cbe0e8f4054d15"></a>

## grpcNetworkClient

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.grpc.transport.GrpcNetworkClient`.

```text
Lcom/linkedin/android/infra/sdui/dagger/SduiNetworkModule;->grpcNetworkClient(Lcom/linkedin/android/infra/data/AppSharedPreferences;Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/NetworkEngine;Lcom/linkedin/android/networking/cookies/LinkedInHttpCookieManager;Lcom/linkedin/android/networking/AppConfig;Ljava/util/concurrent/ExecutorService;)Lcom/linkedin/android/networking/grpc/transport/GrpcNetworkClient;
```


<a id="6908dacf16dc5e68"></a>

## StandardGrid-eHTjO5g

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/layouts/GridKt;->StandardGrid-eHTjO5g(IIILkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function1;FLandroidx/compose/ui/Modifier;Landroidx/compose/runtime/internal/ComposableLambdaImpl;Landroidx/compose/runtime/Composer;I)V
```


<a id="3cb22467528cb24c"></a>

## onChange

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/lix/SduiMessengerNileObserver$1;->onChange(Ljava/lang/String;)V
```


<a id="b822a9caa20f7e8e"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/media/picker/DocumentPickerParams;-><clinit>()V
```


<a id="6fa53f49c6ad326d"></a>

## <clinit>

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/network/ClientArgumentsUtil;-><clinit>()V
```


<a id="6112197dfa5d90e7"></a>

## getClientArguments

DEX: `classes7.dex`. Return: `proto.sdui.ClientArguments`.

```text
Lcom/linkedin/android/infra/sdui/network/ClientArgumentsUtil;->getClientArguments(Lproto/sdui/actions/requests/RequestedArguments;Lcom/linkedin/android/infra/sdui/network/StateHandler;Ljava/lang/String;Ljava/util/Map;Ljava/util/Set;)Lproto/sdui/ClientArguments;
```


<a id="44f082891d87d58a"></a>

## onReceive

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/network/ClientInfoUtil$getClientInfo$receiver$1;->onReceive(Landroid/content/Context;Landroid/content/Intent;)V
```

Model declarations: `Lcom/linkedin/android/infra/sdui/network/ClientInfoUtil;`. See the model inventory for field types.

<a id="2a4841e18ee9ed27"></a>

## getClientInfo

DEX: `classes7.dex`. Return: `proto.frontendinfra.ClientInfo`.

```text
Lcom/linkedin/android/infra/sdui/network/ClientInfoUtil;->getClientInfo()Lproto/frontendinfra/ClientInfo;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/network/ClientInfoUtil;`, `Lproto/frontendinfra/AppPlatform;`, `Lproto/frontendinfra/ColorScheme;`. See the model inventory for field types.

<a id="0108f6d2c679b9b5"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/network/SduiEnvoyRouter$Companion;-><init>(I)V
```


<a id="67910739c5ce0196"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/network/SduiEnvoyRouter;-><clinit>()V
```


<a id="ae71b0bd1f8b96d7"></a>

## access$logRoutingResult

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/network/SduiEnvoyRouter;->access$logRoutingResult(Lcom/linkedin/android/infra/sdui/network/SduiEnvoyRouter;Ljava/lang/String;Ljava/lang/String;ILjava/util/Map;)V
```


<a id="aeecbd3400677e7a"></a>

## resolvePageKey

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/sdui/network/SduiEnvoyRouter;->resolvePageKey(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Ljava/lang/String;
```


<a id="11d5864e3bb12fef"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/network/SduiRequestFactory$Companion;-><init>(I)V
```


<a id="af4c13ff4e1a6d9d"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/network/SduiRequestFactory;-><clinit>()V
```


<a id="94046b419e3ab846"></a>

## getRestProxyRequest-BAHpl2s$default

DEX: `classes4.dex`. Return: `com.linkedin.android.semaphore.util.NetworkManagerUtil$1`.

```text
Lcom/linkedin/android/infra/sdui/network/SduiRequestFactory;->getRestProxyRequest-BAHpl2s$default(Lcom/linkedin/android/infra/sdui/network/SduiRequestFactory;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/google/protobuf/GeneratedMessageLite;Lcom/linkedin/android/networking/interfaces/ResponseListener;Lcom/linkedin/android/infra/sdui/repo/SduiNetworkPerfEventListener;Lkotlin/time/Duration;Ljava/lang/String;II)Lcom/linkedin/android/semaphore/util/NetworkManagerUtil$1;
```


<a id="6b747e2435692fdc"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/network/grpc/SduiGrpcRoutes;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `/actionApi/getAction`, `/actionApi/getActionStream`, `/componentApi/getComponent`, `/componentApi/getComponentStream`, `/pageApi/getPage`, `/pageApi/getPageStream`, `/screenApi/getAppConfig`, `/screenApi/getScreen`, `/screenApi/getScreenStream`.

<a id="ed05b00f1a9cb833"></a>

## route

DEX: `classes4.dex`. Return: `com.linkedin.android.networking.grpc.GrpcMethodRoute`.

```text
Lcom/linkedin/android/infra/sdui/network/grpc/SduiGrpcRoutes;->route(Ljava/lang/String;Ljava/lang/String;Z)Lcom/linkedin/android/networking/grpc/GrpcMethodRoute;
```


<a id="dd5191bfb25ebbcc"></a>

## unregisterQueueKey

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/offline/SduiOfflineActionExecutor;->unregisterQueueKey(Ljava/lang/String;)V
```


<a id="84631a259e3cbbfc"></a>

## loadSnapshot

DEX: `classes4.dex`. Return: `proto.sdui.actions.offline.PendingActionQueue`.

```text
Lcom/linkedin/android/infra/sdui/offline/SduiOfflineActionRepository;->loadSnapshot(Ljava/lang/String;)Lproto/sdui/actions/offline/PendingActionQueue;
```


<a id="7c0ee33bb3455e48"></a>

## saveSnapshot

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/offline/SduiOfflineActionRepository;->saveSnapshot(Ljava/lang/String;Lproto/sdui/actions/offline/PendingActionQueue;)V
```


<a id="9381cb256d5e786a"></a>

## processAction

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/offline/SduiOfflineQueueWorker;->processAction(Lproto/sdui/actions/offline/PendingAction;Ljava/lang/String;Lio/opentelemetry/context/Context;Lcom/linkedin/android/infra/sdui/CloseableRegistry;Lkotlinx/coroutines/CoroutineScope;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/offline/SduiOfflineQueueWorker$processAction$1;`. See the model inventory for field types.

<a id="fc95746ec7805ca2"></a>

## InitialContentLoadedAfterScreenDrawEffect

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/paging/LazyPagingItemsKt;->InitialContentLoadedAfterScreenDrawEffect(Lcom/linkedin/android/infra/sdui/paging/LazyPagingItems;Landroidx/compose/runtime/Composer;I)V
```


<a id="8a821d5d9798c199"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/pem/SduiTracerListener;-><init>(Lcom/linkedin/android/rumclient/RUMClient;Lcom/linkedin/android/tracer/resourceload/NetworkResourceErrorClassifier;Lcom/linkedin/android/tracer/resourceload/ResourceLoadTracer;Lcom/linkedin/android/infra/crashreporter/CrashReporter;)V
```


<a id="6d03e5c16ee417cf"></a>

## prefetch$suspendImpl

DEX: `classes4.dex`. Return: `java.lang.Enum`.

```text
Lcom/linkedin/android/infra/sdui/prefetch/SduiPrefetchHandler;->prefetch$suspendImpl(Lcom/linkedin/android/infra/sdui/prefetch/SduiPrefetchHandler;Ljava/lang/String;Ljava/lang/String;Lcom/google/protobuf/Struct;Lproto/sdui/actions/requests/RequestedArguments;Lcom/linkedin/android/infra/sdui/CloseableRegistry;Lcom/linkedin/android/infra/sdui/SduiRequestInfo;Ljava/util/ArrayList;Lio/opentelemetry/context/Context;Ljava/lang/String;Ljava/lang/String;Ljava/util/List;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Enum;
```


<a id="e704e2860c1179ac"></a>

## Presentation

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/renderers/ContentRenderer;->Presentation(Lcom/linkedin/sdui/viewdata/text/TextModelViewData;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/renderers/ScreenNavigationComponents;ZLcom/linkedin/android/infra/sdui/renderers/PresentationProperties;ZZZLjava/lang/Object;Landroidx/compose/runtime/internal/ComposableLambdaImpl;Landroidx/compose/runtime/Composer;I)V
```


<a id="d4757e2d0a8be384"></a>

## SduiContent

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/renderers/ContentRenderer;->SduiContent(ZLcom/linkedin/android/infra/sdui/renderers/PresentationProperties;Landroidx/lifecycle/LiveData;ZZZLandroidx/compose/runtime/Composer;I)V
```

Model declarations: `Lcom/linkedin/android/infra/sdui/renderers/PresentationProperties;`, `Lproto/sdui/components/core/ColorScheme;`. See the model inventory for field types.

<a id="3d75ba84e974d873"></a>

## NestedScreen

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/renderers/NestedScreenKt;->NestedScreen(Ljava/lang/String;Landroidx/compose/ui/Modifier;Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel;Lkotlin/jvm/functions/Function2;Lkotlin/jvm/functions/Function2;Landroidx/compose/runtime/Composer;II)V
```


<a id="79f71451c0049575"></a>

## RenderRatioTimeoutEffect

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/renderers/RenderRatioTimeoutEffectKt;->RenderRatioTimeoutEffect(Lcom/linkedin/android/infra/sdui/tracking/rum/RenderRatioGate;Landroidx/compose/runtime/Composer;I)V
```


<a id="7fbf5f9f4f48926b"></a>

## StagedUiWarmingWithMockData

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/renderers/WarmupContentRenderer;->StagedUiWarmingWithMockData(Lkotlin/jvm/functions/Function0;Lkotlin/jvm/functions/Function0;Landroidx/compose/runtime/Composer;I)V
```


<a id="0d57a8b9fcdf71a4"></a>

## prepare

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/renderers/animation/NavigationSharedElementCoordinator;->prepare(Landroidx/fragment/app/Fragment;Landroidx/fragment/app/Fragment;Ljava/util/List;Ljava/lang/String;Ljava/lang/String;ZLkotlin/jvm/functions/Function0;Lkotlin/jvm/functions/Function0;)Z
```


<a id="1ea409f56e30f588"></a>

## NavigationSharedElementIdentity

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/renderers/animation/NavigationSharedElementModifiersKt;->NavigationSharedElementIdentity(Lcom/linkedin/sdui/viewdata/SduiComponentViewData;Lcom/linkedin/android/infra/sdui/renderers/animation/NavigationSharedElementRegistry;Lkotlin/jvm/functions/Function2;Landroidx/compose/runtime/Composer;I)V
```

Model declarations: `Lcom/linkedin/sdui/viewdata/animation/SharedElementViewData;`. See the model inventory for field types.

<a id="c44e1a3c8c18e60d"></a>

## NavigationSharedElementLoadingState

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/renderers/animation/NavigationSharedElementModifiersKt;->NavigationSharedElementLoadingState(ZLandroidx/compose/runtime/Composer;I)V
```


<a id="0eff109304dc9451"></a>

## navigationSharedElementCapture

DEX: `classes4.dex`. Return: `androidx.compose.ui.Modifier`.

```text
Lcom/linkedin/android/infra/sdui/renderers/animation/NavigationSharedElementModifiersKt;->navigationSharedElementCapture(ILandroidx/compose/runtime/Composer;Landroidx/compose/ui/Modifier;Lcom/linkedin/sdui/viewdata/SduiComponentViewData;)Landroidx/compose/ui/Modifier;
```


<a id="16292ce71f7d8e68"></a>

## navigationSharedElementExclusion

DEX: `classes4.dex`. Return: `androidx.compose.ui.Modifier`.

```text
Lcom/linkedin/android/infra/sdui/renderers/animation/NavigationSharedElementModifiersKt;->navigationSharedElementExclusion(ILandroidx/compose/runtime/Composer;Landroidx/compose/ui/Modifier;Lcom/linkedin/sdui/viewdata/SduiComponentViewData;)Landroidx/compose/ui/Modifier;
```


<a id="f9ee6cf17f0e912d"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/renderers/animation/NavigationSharedElementSession$start$1$3;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="314a071cb7d57e31"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/renderers/expandablebottomsheet/ExpandableBottomSheetKt$$ExternalSyntheticLambda10;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="4f2d05aee2e92a71"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/renderers/moonshots/businesscard/BusinessCardMotionEffectsKt$rememberBusinessCardGlossNormal$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="bfb2c2be031054d7"></a>

## invoke

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/reorderable/DraggableKt$dragHandle$4;->invoke(Landroidx/compose/ui/input/pointer/PointerInputScope;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="a26385b688fc62e5"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse$completeOnRelease$1$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="1f930f2524c9276a"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse$completeOnRelease$1$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="1921ec5b1a04ba3a"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse$data$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="5f41762d56fc092d"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse$data$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="8310f140d0d7e272"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse$special$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="ac59678cd4f19441"></a>

## emit

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse$special$$inlined$map$1$2;->emit(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="2d22b1f4bfc4b9cb"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse$special$$inlined$transform$1$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="91f723f889dae0b8"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse$special$$inlined$transform$2$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="82578489aa5df387"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/CacheCoordinatedResponse;-><init>(Lkotlinx/coroutines/flow/Flow;ZLkotlinx/coroutines/flow/Flow;JLcom/linkedin/android/infra/sdui/CloseableRegistry;Lcom/linkedin/android/infra/sdui/repo/SduiRepository$$ExternalSyntheticLambda8;Lcom/linkedin/android/infra/sdui/repo/SduiRepository$$ExternalSyntheticLambda8;Lkotlinx/coroutines/CompletableDeferredImpl;Lcom/linkedin/android/infra/sdui/view/SduiFragment$$ExternalSyntheticLambda12;)V
```


<a id="780e4b69ad950fad"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl$Companion;-><init>(I)V
```


<a id="0e6dc068fb09ded6"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;-><clinit>()V
```


<a id="222dc41af877d48c"></a>

## clear

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;->clear(Ljava/lang/String;Lio/opentelemetry/context/Context;)V
```


<a id="15f23e677f2d4112"></a>

## clearPageAtIndex

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;->clearPageAtIndex(Ljava/lang/String;ILio/opentelemetry/context/Context;)V
```


<a id="65c346e93b4b9ad8"></a>

## readCollectionIds

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;->readCollectionIds(ILjava/lang/String;)Ljava/util/List;
```


<a id="1fa4eed86c7552cb"></a>

## readNextIndex

DEX: `classes4.dex`. Return: `int`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;->readNextIndex(Ljava/lang/String;)I
```


<a id="555ca945f6f02da5"></a>

## removeItem

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;->removeItem(Lio/opentelemetry/context/Context;Ljava/lang/String;Ljava/lang/String;)Z
```


<a id="abf137403e5104ca"></a>

## writeCollectionIds

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;->writeCollectionIds(Ljava/lang/String;ILjava/util/List;Lio/opentelemetry/context/Context;)V
```


<a id="fa90a15738a61674"></a>

## writeNextIndex

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/CollectionIdStoreImpl;->writeNextIndex(Ljava/lang/String;ILio/opentelemetry/context/Context;)V
```


<a id="8edc40752fedd500"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore$DiscardingOutputStream;-><clinit>()V
```


<a id="024c715728babe43"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore$hydratePersistedTemplates$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="cfec190257d11f9b"></a>

## access$hydratePersistedTemplates

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->access$hydratePersistedTemplates(Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="b2bc699609c7e0b8"></a>

## ensureRawTemplatesAvailable

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->ensureRawTemplatesAvailable(Ljava/util/Set;)Z
```


<a id="c6de8c0cd1c491ef"></a>

## getOrCompileTemplate

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->getOrCompileTemplate(JLcom/linkedin/sdui/ScreenContext;Lkotlinx/coroutines/android/HandlerContext$$ExternalSyntheticLambda2;)Ljava/lang/Object;
```


<a id="7438b1d3e58d63cf"></a>

## getRawTemplate

DEX: `classes4.dex`. Return: `proto.sdui.components.core.Component`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->getRawTemplate(J)Lproto/sdui/components/core/Component;
```


<a id="807375a8fc513efc"></a>

## getTemplateUsages

DEX: `classes4.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->getTemplateUsages(Lcom/linkedin/sdui/ScreenContext;)Ljava/util/Map;
```


<a id="e5b05f7d1d7e1399"></a>

## hasTemplate

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->hasTemplate(J)Z
```


<a id="703e7464149ca801"></a>

## persistRawTemplates

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->persistRawTemplates(Ljava/util/Set;Lkotlin/jvm/functions/Function1;)V
```


<a id="e347a04fc146812a"></a>

## putRawTemplates

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->putRawTemplates(Ljava/util/LinkedHashMap;)V
```


<a id="f96762f21f333416"></a>

## recordTemplateUsage

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/DiskBackedSduiTemplateStore;->recordTemplateUsage(JLcom/linkedin/sdui/ScreenContext;Ljava/lang/String;)V
```


<a id="445c0c1ca9ecc046"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/EarlyScreenRequestCallbacks$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/EarlyScreenRequestCallbacks$$ExternalSyntheticLambda0;`. See the model inventory for field types.

<a id="f54b9275d76f5f3c"></a>

## transform

DEX: `classes4.dex`. Return: `java.util.concurrent.CompletableFuture`.

```text
Lcom/linkedin/android/infra/sdui/repo/EarlyScreenRequestCallbacks;->transform(Lproto/sdui/components/core/Component;Lproto/frontendinfra/ResponseContext;)Ljava/util/concurrent/CompletableFuture;
```


<a id="d3e7aec5fdd3c861"></a>

## clear

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemoryCollectionStore;->clear(Lcom/linkedin/android/infra/sdui/state/StateKey;Lio/opentelemetry/context/Context;)V
```


<a id="af7aa2883e00dc96"></a>

## moveItemToCollection

DEX: `classes4.dex`. Return: `proto.sdui.components.core.Component`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemoryCollectionStore;->moveItemToCollection(Lcom/linkedin/android/infra/sdui/state/StateKey;Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/lang/String;Lcom/linkedin/sdui/transformer/state/ItemAddedPosition;Ljava/lang/String;Lio/opentelemetry/context/Context;Ljava/lang/String;)Lproto/sdui/components/core/Component;
```


<a id="ad00b0a07f0f7fbd"></a>

## removeAfter

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemoryCollectionStore;->removeAfter(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/lang/String;Lio/opentelemetry/context/Context;)V
```


<a id="471875d07f64ef5a"></a>

## removeBefore

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemoryCollectionStore;->removeBefore(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/lang/String;Lio/opentelemetry/context/Context;)V
```


<a id="15f1059d7540747d"></a>

## upsertAt

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemoryCollectionStore;->upsertAt(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/util/List;Lio/opentelemetry/context/Context;Lcom/linkedin/sdui/transformer/state/ItemAddedPosition;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="72a2ef4affbe683c"></a>

## ensureRawTemplatesAvailable

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;->ensureRawTemplatesAvailable(Ljava/util/Set;)Z
```


<a id="325f3deac6d7d78b"></a>

## getOrCompileTemplate

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;->getOrCompileTemplate(JLcom/linkedin/sdui/ScreenContext;Lkotlinx/coroutines/android/HandlerContext$$ExternalSyntheticLambda2;)Ljava/lang/Object;
```


<a id="d613df5a6c41b410"></a>

## getRawTemplate

DEX: `classes4.dex`. Return: `proto.sdui.components.core.Component`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;->getRawTemplate(J)Lproto/sdui/components/core/Component;
```


<a id="bcd78c437c89cf51"></a>

## getTemplateUsages

DEX: `classes4.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;->getTemplateUsages(Lcom/linkedin/sdui/ScreenContext;)Ljava/util/Map;
```


<a id="4f08351654ce7cfe"></a>

## hasTemplate

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;->hasTemplate(J)Z
```


<a id="1625fee1c10a7e80"></a>

## persistRawTemplates

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;->persistRawTemplates(Ljava/util/Set;Lkotlin/jvm/functions/Function1;)V
```


<a id="d5a2597d42dfa7b9"></a>

## putRawTemplates

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;->putRawTemplates(Ljava/util/LinkedHashMap;)V
```


<a id="a5deed657cc1e69d"></a>

## recordTemplateUsage

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/InMemorySduiTemplateStore;->recordTemplateUsage(JLcom/linkedin/sdui/ScreenContext;Ljava/lang/String;)V
```


<a id="4e2894549789bc56"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedAppConfigLookup$Hit;-><init>(Lcom/linkedin/android/infra/sdui/repo/AppConfigScreenLoadingData;Ljava/lang/String;)V
```


<a id="1cb39d203b3498e8"></a>

## hashCode

DEX: `classes4.dex`. Return: `int`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedAppConfigLookup$Hit;->hashCode()I
```


<a id="14c766e378506da3"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedAppConfigLookup$NotConfigured;-><clinit>()V
```


<a id="d9d7062cbb87b0b8"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedAppConfigLookup$NotConfigured;-><init>()V
```


<a id="52a2f75e3700968e"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedAppConfigLookup$Unavailable;-><init>(Lcom/linkedin/android/infra/sdui/repo/NormalizedAppConfigLookup$Reason;)V
```


<a id="d46b9efec626c48a"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedAppConfigLookup;-><init>(I)V
```


<a id="52414a64102b5a52"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey$Companion;-><init>(I)V
```


<a id="e87d9bf57e4893e4"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;-><clinit>()V
```


<a id="35c3e396e61eabba"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$Companion;-><init>(I)V
```


<a id="081c3acd2424955f"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$loadIdsIfCached$1$values$2;-><clinit>()V
```


<a id="86ffe7ee55422d6d"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$persistBatchToDisk$4;-><clinit>()V
```


<a id="a3533b62af2f952d"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$persistMetadata$1$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="e5812b86c6a2cdea"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$persistMetadata$1$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="81cc547d8a2c2564"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$persistSnapshot$2;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$persistSnapshot$2;`. See the model inventory for field types.

<a id="d98066f5768fc676"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$persistSnapshot$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="fefd2916aaba0e6a"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$persistSnapshot$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$persistSnapshot$2;`. See the model inventory for field types.

<a id="daf0f4caf4d43a06"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$removeAfter$1$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="59a6442f332b0248"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$removeAfter$1$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="7f3743dc67ad6045"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$removeAfter$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="4b51962edd2edde0"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$updateNamespaceMembership$1$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="9274ccb6e0131d7f"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$updateNamespaceMembership$1$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="1f8ce29c6b7c1308"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$updateNamespaceMembership$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="275baff6edee57ff"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;-><clinit>()V
```


<a id="00f2d60c61e36024"></a>

## access$deleteComponents

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->access$deleteComponents(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;Ljava/util/List;)V
```


<a id="51c1e13978664e23"></a>

## access$persistIdsToDisk

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->access$persistIdsToDisk(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;Ljava/lang/String;Ljava/util/List;Lio/opentelemetry/context/Context;)V
```


<a id="6d3d00ce29399ade"></a>

## clear

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->clear(Lcom/linkedin/android/infra/sdui/state/StateKey;Lio/opentelemetry/context/Context;)V
```


<a id="62c2a85ba7747418"></a>

## clearMetadata

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->clearMetadata(Lcom/linkedin/android/infra/sdui/state/StateKey;)V
```


<a id="84e0a519c6841ffd"></a>

## collectionCacheKey

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->collectionCacheKey(Lcom/linkedin/android/infra/sdui/state/StateKey;)Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;
```


<a id="60dfad4273041206"></a>

## collectionCacheKeyForWrite

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.NormalizedCollectionKey`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->collectionCacheKeyForWrite(Lcom/linkedin/android/infra/sdui/state/StateKey;)Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$PendingComponent;`. See the model inventory for field types.

<a id="e0e18ddf01d4d3e1"></a>

## getAllItems

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->getAllItems(Lcom/linkedin/android/infra/sdui/state/StateKey;)Ljava/util/List;
```


<a id="b44fffa62d61b433"></a>

## getAllItemsLocked

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->getAllItemsLocked(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;)Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl$PendingComponent;`. See the model inventory for field types.

<a id="5d140aee3d9d61ef"></a>

## getItemIds

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->getItemIds(Lcom/linkedin/android/infra/sdui/state/StateKey;)Ljava/util/List;
```


<a id="c7f0f4550a72bf0a"></a>

## getPersistedCollectionKeys

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->getPersistedCollectionKeys(Ljava/lang/String;)Ljava/util/List;
```


<a id="f662ad68742ae34c"></a>

## loadIdsIfCached

DEX: `classes4.dex`. Return: `java.lang.Boolean`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->loadIdsIfCached(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;)Ljava/lang/Boolean;
```


<a id="9aa6a647ad89c5e5"></a>

## moveItem

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->moveItem(Lcom/linkedin/android/infra/sdui/state/StateKey;IILio/opentelemetry/context/Context;)V
```


<a id="1d8d8c463ddcf3dd"></a>

## moveItemToCollection

DEX: `classes4.dex`. Return: `proto.sdui.components.core.Component`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->moveItemToCollection(Lcom/linkedin/android/infra/sdui/state/StateKey;Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/lang/String;Lcom/linkedin/sdui/transformer/state/ItemAddedPosition;Ljava/lang/String;Lio/opentelemetry/context/Context;Ljava/lang/String;)Lproto/sdui/components/core/Component;
```


<a id="d8de446cc54bfe97"></a>

## persistMetadata

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->persistMetadata(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/util/Set;Lcom/linkedin/android/infra/sdui/components/DividerKt$$ExternalSyntheticLambda1;)V
```


<a id="4a461daa2fd10c24"></a>

## persistSnapshot$default

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->persistSnapshot$default(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;Ljava/util/List;Ljava/util/List;Lio/opentelemetry/context/Context;Ljava/lang/String;I)V
```


<a id="55565d2e1e495366"></a>

## purgeFromDisk

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->purgeFromDisk(Lcom/linkedin/android/infra/sdui/state/StateKey;)V
```


<a id="8195bda47fc640f8"></a>

## readAllIds

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->readAllIds(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;)Ljava/util/List;
```


<a id="a62bf287b35cf2ee"></a>

## readMetadataKeys

DEX: `classes4.dex`. Return: `java.util.Set`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->readMetadataKeys(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;)Ljava/util/Set;
```


<a id="d28bd90b60ed2d97"></a>

## readNamespaceMembers

DEX: `classes4.dex`. Return: `java.util.Set`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->readNamespaceMembers(Ljava/lang/String;)Ljava/util/Set;
```


<a id="5b62054d53365dcc"></a>

## removeAfter

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->removeAfter(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/lang/String;Lio/opentelemetry/context/Context;)V
```


<a id="a985ea5391b681e5"></a>

## removeBefore

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->removeBefore(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/lang/String;Lio/opentelemetry/context/Context;)V
```


<a id="24bcf3b7789fe525"></a>

## removeItem

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->removeItem(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/lang/String;Lio/opentelemetry/context/Context;)V
```


<a id="9b19d8751bc7da30"></a>

## removePendingComponents

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->removePendingComponents(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;Ljava/util/List;)V
```


<a id="a0b9977b81305280"></a>

## updateNamespaceMembership

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->updateNamespaceMembership(Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionKey;Z)V
```


<a id="c9901ecd75144f8b"></a>

## upsertAt

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/NormalizedCollectionStoreImpl;->upsertAt(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/util/List;Lio/opentelemetry/context/Context;Lcom/linkedin/sdui/transformer/state/ItemAddedPosition;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="2efafc415efab7d7"></a>

## apply

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$$ExternalSyntheticLambda1;->apply(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="c23f4091918e177a"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1$responseListener$1$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="e1c0aabb2273fc8e"></a>

## enqueueRequest

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1$responseListener$1;->enqueueRequest()V
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1$responseListener$1;`. See the model inventory for field types.

<a id="8241743c607a90a2"></a>

## onFailure

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1$responseListener$1;->onFailure(ILjava/lang/Object;Ljava/util/Map;Ljava/io/IOException;)V
```


<a id="d22b4fe0d7c12dc5"></a>

## onSuccess

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1$responseListener$1;->onSuccess(ILjava/lang/Object;Ljava/util/Map;)V
```


<a id="02f9b27d8e790e0a"></a>

## parseErrorResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1$responseListener$1;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="0f3ace66900456ef"></a>

## parseSuccessResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1$responseListener$1;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="39f3c6307235399f"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1;`. See the model inventory for field types.

<a id="406991742a2877ab"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="b404e7899c5d04d8"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager$createStreamingFlow$1;`. See the model inventory for field types.

<a id="09a7e474eb076f92"></a>

## connect

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/RealtimeConnectionManager;->connect()V
```


<a id="471f1dfb8d70e237"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$$ExternalSyntheticLambda11;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="9c9bce9c12836687"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$$ExternalSyntheticLambda35;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="c7798eaf5fffa61c"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$$ExternalSyntheticLambda4;->run()V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/social/ReactionType;`. See the model inventory for field types.

<a id="192b3337f92aada7"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$$ExternalSyntheticLambda5;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="239716aba1119326"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$getNormalizedAppConfigScreenLoadingComponent$screenIds$1;-><clinit>()V
```


<a id="55aaff50cd8fce54"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$getScreen$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="dc6801fad808fc46"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$getScreen$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="16defb81042ff7ec"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$getScreen$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="220378769d6f4b74"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$persistAppConfigDependenciesAndWrite$writeEntries$1$1;-><clinit>()V
```


<a id="de5c71871cc3934a"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$validateArgsMatch$cacheArgs$1;-><clinit>()V
```


<a id="f64ab94bbf0c625d"></a>

## invoke

DEX: `classes.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$writeBatchToCache$2$1$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="2f84c00c88cfb844"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$writeNormalizedAppConfigDataToCache$previousScreenIds$1;-><clinit>()V
```


<a id="ce07ee9a2d8ff750"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$writeRenderableToCache$1$1$1$1;-><clinit>()V
```


<a id="a6fd24d96ac29c79"></a>

## decompressIfNeeded

DEX: `classes4.dex`. Return: `java.nio.ByteBuffer`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->decompressIfNeeded(Ljava/nio/ByteBuffer;Ljava/lang/String;)Ljava/nio/ByteBuffer;
```


<a id="5b71732ad0d30e4b"></a>

## getBatchFromCache$default

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->getBatchFromCache$default(Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;Ljava/util/List;Ljava/lang/Object;Ljava/util/Map;Landroidx/compose/material/TabKt$$ExternalSyntheticLambda0;Lkotlin/jvm/functions/Function1;I)Ljava/util/List;
```


<a id="cb70265790dbe256"></a>

## getBatchFromCache

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->getBatchFromCache(Ljava/util/List;Ljava/lang/Object;Ljava/util/Map;Lkotlin/jvm/functions/Function3;Lkotlin/jvm/functions/Function1;)Ljava/util/List;
```


<a id="02ab7c50d98ff279"></a>

## getCollectionDataFromCache

DEX: `classes4.dex`. Return: `proto.sdui.PageResponse`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->getCollectionDataFromCache(Lio/opentelemetry/context/Context;Ljava/lang/String;Ljava/lang/String;)Lproto/sdui/PageResponse;
```


<a id="60979de4b4b8ec98"></a>

## getFromCache

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->getFromCache(Ljava/lang/String;Lkotlin/jvm/functions/Function1;)Ljava/lang/Object;
```


<a id="7cd04ef7c6578441"></a>

## getScreenImmediate

DEX: `classes4.dex`. Return: `com.linkedin.android.architecture.data.Resource`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->getScreenImmediate(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/sdui/data/ComponentTransformer;Lcom/linkedin/sdui/data/TrackingTransformer;Lcom/linkedin/android/architecture/data/RequestMetadata;Lcom/linkedin/android/infra/sdui/CloseableRegistry;Lcom/google/protobuf/Struct;Ljava/lang/String;Ljava/util/List;)Lcom/linkedin/android/architecture/data/Resource;
```


<a id="d05bb50c066774f4"></a>

## getTemplateAwareFromCache

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->getTemplateAwareFromCache(Ljava/lang/String;Lkotlin/jvm/functions/Function1;)Ljava/lang/Object;
```


<a id="50391f240bea510b"></a>

## readBatchFromCacheWithOutcomes

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.SduiCacheRepository$BatchReadResult`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->readBatchFromCacheWithOutcomes(Ljava/util/ArrayList;Lkotlin/jvm/functions/Function1;)Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$BatchReadResult;
```


<a id="0f1b44f1dadd3ff6"></a>

## readFromCacheWithoutStateValidation$infra_sdui_repo

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->readFromCacheWithoutStateValidation$infra_sdui_repo(Ljava/lang/String;Lkotlin/jvm/functions/Function1;)Ljava/lang/Object;
```


<a id="482381769b4fa762"></a>

## reportBatchWriteFailure

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->reportBatchWriteFailure(Ljava/io/IOException;JJIILjava/lang/String;)V
```


<a id="694089dd22f8aff0"></a>

## serializeRenderable

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.SduiCacheRepository$SerializedRenderable`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->serializeRenderable(Lcom/google/protobuf/GeneratedMessageLite;)Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository$SerializedRenderable;
```


<a id="d4af88a9f7aeaddf"></a>

## serializeStateUpdateEntries

DEX: `classes4.dex`. Return: `java.util.ArrayList`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->serializeStateUpdateEntries(Ljava/util/ArrayList;Ljava/util/List;)Ljava/util/ArrayList;
```


<a id="d563e6502f71c036"></a>

## setServedScreenId

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->setServedScreenId(Lio/opentelemetry/api/trace/Span;Lproto/sdui/ScreenResponse;Ljava/lang/String;)V
```


<a id="c377e72efe09c8f0"></a>

## writeBatchToCache$default

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->writeBatchToCache$default(Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;Ljava/util/List;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function2;Lkotlin/jvm/functions/Function2;Lio/opentelemetry/context/Context;Lkotlin/jvm/functions/Function1;Ljava/util/Collection;Ljava/lang/String;I)V
```


<a id="690b02db846eabd9"></a>

## writeBatchToCache$lambda$1$finish

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->writeBatchToCache$lambda$1$finish(Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;Ljava/util/concurrent/atomic/AtomicReference;Ljava/util/ArrayList;Lio/opentelemetry/api/trace/Span;Lcom/linkedin/android/infra/sdui/repo/SduiRepository$$ExternalSyntheticLambda10;Ljava/lang/Throwable;J)V
```


<a id="b6332dfbdb0f2de2"></a>

## writeCollectionDataToCache

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->writeCollectionDataToCache(Ljava/lang/String;Ljava/lang/String;Lproto/sdui/PageResponse;Lio/opentelemetry/context/Context;)V
```


<a id="3c75647ab10fb728"></a>

## writeScreenDataToCache

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->writeScreenDataToCache(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lproto/sdui/ScreenResponse;Lcom/google/protobuf/Struct;)V
```


<a id="f36ac9ae6efe3a24"></a>

## writeToCache$default

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->writeToCache$default(ILcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;Lio/opentelemetry/context/Context;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="9ab913900200d076"></a>

## writeToCache$default

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->writeToCache$default(Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;Ljava/lang/String;Lcom/google/protobuf/GeneratedMessageLite;Lio/opentelemetry/context/Context;Lcom/linkedin/android/infra/sdui/reorderable/DraggableKt$$ExternalSyntheticLambda3;Ljava/lang/String;I)V
```


<a id="c5f608126c7a6018"></a>

## writeToCache

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;->writeToCache(Ljava/lang/String;Lcom/google/protobuf/GeneratedMessageLite;Lio/opentelemetry/context/Context;Lkotlin/jvm/functions/Function1;Ljava/lang/String;)V
```


<a id="76958cc76ace2bc0"></a>

## invoke

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiEarlyScreenRequest$attach$3;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="f9ba08a3d08db936"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiEarlyScreenRequest;-><init>(Lcom/linkedin/android/infra/sdui/repo/SduiEarlyScreenRequestKey;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="336972e67dcb10dc"></a>

## createEarlyScreenRequestKey

DEX: `classes4.dex`. Return: `com.linkedin.android.infra.sdui.repo.SduiEarlyScreenRequestKey`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiEarlyScreenRequestKt;->createEarlyScreenRequestKey(Landroid/os/Bundle;)Lcom/linkedin/android/infra/sdui/repo/SduiEarlyScreenRequestKey;
```


<a id="24b67cb12a7392f7"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiNetworkPerfEventListener;-><init>(Lcom/linkedin/android/infra/sdui/pem/SduiTracerListener;Lcom/linkedin/android/infra/sdui/pem/SduiNetworkRequestKey;Lcom/linkedin/android/infra/sdui/repo/SduiRepositoryPerfListenerImpl;)V
```


<a id="ca595bbcf6845cf5"></a>

## networkMetricsReceived

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiNetworkPerfEventListener;->networkMetricsReceived(Lcom/linkedin/android/networking/engines/cronet/CronetNetworkMetrics;)V
```


<a id="1c0fbf577f6c035a"></a>

## ensureRawTemplatesAvailable

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRawTemplateStore;->ensureRawTemplatesAvailable(Ljava/util/Set;)Z
```


<a id="77ad6fc1c28f2a6f"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$$ExternalSyntheticLambda12;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="cf1117c9b93d62d7"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$$ExternalSyntheticLambda13;->invoke()Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/careers/nba/NextBestActionCardViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionCTA;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionSubmissionContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionSubmissionContextForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/nba/SeekerNextBestActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/genericinvitations/GenericInvitationType;`. See the model inventory for field types.

<a id="7e986185634eadec"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$$ExternalSyntheticLambda2;->invoke()Ljava/lang/Object;
```


<a id="5ae3545bb044b049"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$$ExternalSyntheticLambda6;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="27e61335b71f6520"></a>

## invoke

DEX: `classes7.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$$ExternalSyntheticLambda8;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="8a8fe7591c6861c2"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$executeActionInBackground$3;-><clinit>()V
```


<a id="d0661d0adb5c795c"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$executeActionInBackground$noOpTracking$1;-><init>()V
```


<a id="ed740bcab0c1d311"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getAction$1;-><clinit>()V
```


<a id="9412c7765f01b7b6"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getAction$3;-><clinit>()V
```


<a id="a824c9702f06aa9f"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getAction$5;-><clinit>()V
```


<a id="777ba55e26292471"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getAppConfig$1;-><clinit>()V
```


<a id="681ee8b107c8e7bc"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponent$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="63b3026862c8b016"></a>

## emit

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponent$$inlined$map$1$2;->emit(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewHeader;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeViewHeaderType;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/messenger/Conversation;`. See the model inventory for field types.

<a id="ddf7e87811ee831e"></a>

## collect

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponent$$inlined$map$1;->collect(Lkotlinx/coroutines/flow/FlowCollector;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="b40c58cc0737cffd"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponent$1$1;-><clinit>()V
```


<a id="86358196a878c3a3"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponent$responseFlow$1;-><clinit>()V
```


<a id="15a4ba723d078bb7"></a>

## <clinit>

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponentStream$1$1;-><clinit>()V
```


<a id="efcdf05251eef932"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponentStream$4;-><clinit>()V
```


<a id="89e4626ca32e9486"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponentStream$5;-><clinit>()V
```


<a id="f9951b4940ac185e"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getComponentStream$7$1;-><clinit>()V
```


<a id="c7440db5d9f7d5c5"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPage$1;-><clinit>()V
```


<a id="d51da65f49415577"></a>

## <clinit>

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$1$1;-><clinit>()V
```


<a id="1e7104ef58838a98"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$4;-><clinit>()V
```


<a id="2aea192f0168958e"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$5;-><clinit>()V
```


<a id="e7de3c24617f0668"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$7$1;-><clinit>()V
```


<a id="8854508abc5d758e"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$7;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="4d3e2e81c354472e"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$7;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="310cdf3416d3e9e1"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$7;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.

<a id="c7b4e65353cba720"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$8;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="951ec46e5e715d26"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$8;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="032e52a1088ffc81"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$8;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="76da5963b05a66a5"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$9;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="7e7915febc2e8fc5"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$9;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="d832397ff3611e70"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getPageStream$9;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="75caccfef4cc0965"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreen$$inlined$transform$1$1$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="817faf7a465db8ed"></a>

## emit

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreen$$inlined$transform$1$1;->emit(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="c52d1d74ed753d0a"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreen$$inlined$transform$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="7ce053beec939ef6"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreen$$inlined$transform$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="364445d8e1ca4657"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreen$$inlined$transform$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="4511d6df04745444"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreen$networkFlow$1;-><clinit>()V
```


<a id="d56bbc2ccee6a680"></a>

## <clinit>

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreenStream$2$1;-><clinit>()V
```


<a id="4ba094a7a757fe04"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreenStream$5;-><clinit>()V
```


<a id="de813b2f12d82136"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreenStream$6;-><clinit>()V
```


<a id="4437157718d70a03"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$getScreenStream$8$1;-><clinit>()V
```


<a id="4e0f489659bb9aa7"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="4f777110a0041c11"></a>

## onFailure

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2$createRequest$1$responseListener$1;->onFailure(ILjava/lang/Object;Ljava/util/Map;Ljava/io/IOException;)V
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2$createRequest$1$responseListener$1;`. See the model inventory for field types.

<a id="9c95aead16dd6f3b"></a>

## onSuccess

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2$createRequest$1$responseListener$1;->onSuccess(ILjava/lang/Object;Ljava/util/Map;)V
```


<a id="b18facebc21761b4"></a>

## parseErrorResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2$createRequest$1$responseListener$1;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="918790076000174c"></a>

## parseSuccessResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2$createRequest$1$responseListener$1;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="e6fb8db420d95b40"></a>

## setTreeId$1

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2$createRequest$1$responseListener$1;->setTreeId$1(Ljava/lang/String;)V
```


<a id="a6be4416dd7eea09"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2;`. See the model inventory for field types.

<a id="3839863f07bf9d5d"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="32410208b04b227d"></a>

## invokeSuspend$createRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.semaphore.util.NetworkManagerUtil$1`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2;->invokeSuspend$createRequest(Lkotlinx/coroutines/channels/ProducerScope;Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/sdui/pem/SduiNetworkRequestKey;ZLjava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/google/protobuf/GeneratedMessageLite;Lproto/sdui/common/RequestMetadata;ILio/opentelemetry/context/Context;Lcom/linkedin/android/architecture/data/RequestMetadata;Ljava/lang/String;Lkotlin/jvm/functions/Function2;Lkotlin/jvm/internal/Ref$IntRef;ILkotlin/jvm/internal/Ref$ObjectRef;Lkotlin/jvm/functions/Function0;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/sdui/data/ComponentTransformer;Lcom/linkedin/android/litrackingcompose/ui/ViewNameHierarchyNode;Lcom/linkedin/sdui/data/TrackingTransformer;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function1;)Lcom/linkedin/android/semaphore/util/NetworkManagerUtil$1;
```


<a id="5bff3438de758e9f"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeNetworkCall$2;`. See the model inventory for field types.

<a id="de9192fab5e837b1"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeScreenNetworkCall$1;-><clinit>()V
```


<a id="05159eb194ad0a58"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1$responseListener$1$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="7618d1287123182a"></a>

## onFailure

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1$responseListener$1;->onFailure(ILjava/lang/Object;Ljava/util/Map;Ljava/io/IOException;)V
```


<a id="917b39e50ea2fdc2"></a>

## onSuccess

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1$responseListener$1;->onSuccess(ILjava/lang/Object;Ljava/util/Map;)V
```


<a id="96de75d42b7aa448"></a>

## parseErrorResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1$responseListener$1;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="ce6f92bc8d917955"></a>

## parseSuccessResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1$responseListener$1;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="c1cc24c9416525ea"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1;`. See the model inventory for field types.

<a id="97d51008ff46dc83"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="ed66c9a55d2e82e7"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingCall$1;`. See the model inventory for field types.

<a id="e8f1db6e6368a66e"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingNetworkCall$1;-><clinit>()V
```


<a id="6fdb434f06072166"></a>

## onFailure

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingNetworkCall$2$responseListener$1;->onFailure(ILjava/lang/Object;Ljava/util/Map;Ljava/io/IOException;)V
```


<a id="782a860422b704af"></a>

## onSuccess

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingNetworkCall$2$responseListener$1;->onSuccess(ILjava/lang/Object;Ljava/util/Map;)V
```


<a id="23c572b38c22e1d4"></a>

## parseErrorResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingNetworkCall$2$responseListener$1;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="1fe8663850764dd8"></a>

## parseSuccessResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingNetworkCall$2$responseListener$1;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="14405e6f39f7409a"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingNetworkCall$2;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="d99d5314d610704b"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingNetworkCall$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="b93bd3b169ed9b8e"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$makeStreamingNetworkCall$2;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="83971b46056fa696"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1$dispatchActionEnvelope$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="37c54bf5b79c7ae5"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1$job$1$1$emit$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="06bf4929817079f2"></a>

## emit

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1$job$1$1;->emit(Lcom/linkedin/android/architecture/data/Resource;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="79f6e438e67aedfb"></a>

## emit

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1$job$1$1;->emit(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Ljava/lang/Object;
```


<a id="1245e252e663c2fa"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1$job$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="2f105296a0a3b0e7"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1$job$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="0e900f8a0bacf31b"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1$job$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="801c162c1c8bd770"></a>

## access$invokeSuspend$emitUnsatisfiedActions

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1;->access$invokeSuspend$emitUnsatisfiedActions(Lcom/linkedin/android/infra/sdui/repo/StreamingExpectationState;Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Lkotlin/jvm/functions/Function2;Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1$job$1;)Ljava/lang/Object;
```


<a id="8e73d8b00d485353"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="4930fc9d7dd39867"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="c2f63ff8e2c8e8bc"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository$primaryThenActionsStream$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="6eec042862fb0c58"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;-><init>(Lcom/linkedin/android/infra/sdui/network/StateHandler;Lcom/linkedin/sdui/transformer/state/CollectionStateManager;Lcom/linkedin/android/infra/sdui/SduiNetworkConfig;Lcom/linkedin/android/infra/sdui/network/SduiRequestFactory;Lcom/linkedin/android/infra/sdui/network/SduiNetworkClient;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/android/rumclient/RUMClient;Lcom/linkedin/android/tracer/resourceload/NetworkResourceErrorClassifier;Lcom/linkedin/android/tracer/resourceload/ResourceLoadTracer;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/infra/crashreporter/CrashReporter;Lcom/linkedin/android/infra/sdui/network/ClientInfoUtil;Lcom/linkedin/android/infra/sdui/repo/SduiCacheRepository;Lcom/linkedin/android/infra/sdui/repo/StateEvaluator;Lcom/linkedin/android/infra/sdui/network/InternetConnectionMonitor;Lcom/linkedin/android/infra/sdui/tracking/PageInstanceRegistry;Lcom/linkedin/android/infra/sdui/tracking/SduiPerfTrackingHandler;Lcom/linkedin/android/infra/sdui/tracking/SduiOtelTracer;Lcom/linkedin/android/infra/sdui/lix/SduiLixHelper;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/sdui/network/RealtimeRequestHandler;Lcom/linkedin/android/infra/sdui/repo/PemUtil;Lcom/linkedin/android/infra/sdui/repo/SduiRawTemplateStore;Landroid/os/Handler;Lcom/linkedin/android/infra/sdui/repo/SduiEarlyScreenRequestSlot;)V
```


<a id="6a7a5dc093056233"></a>

## access$enqueueRequest

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->access$enqueueRequest(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Lcom/linkedin/android/networking/request/AbstractRequest;)V
```


<a id="0d6837a874add787"></a>

## access$handlePrimaryStreamResponse

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->access$handlePrimaryStreamResponse(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Lcom/google/protobuf/GeneratedMessageLite;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/CloseableRegistry;)V
```


<a id="747e248809ddebfb"></a>

## access$httpError

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->access$httpError(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/String;
```


<a id="59902c757127c5d9"></a>

## access$parseStreamPrimaryResponse

DEX: `classes4.dex`. Return: `com.google.protobuf.GeneratedMessageLite`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->access$parseStreamPrimaryResponse(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Lcom/google/protobuf/GeneratedMessageLite;Lkotlin/jvm/functions/Function0;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/sdui/data/ComponentTransformer;Lcom/linkedin/android/litrackingcompose/ui/ViewNameHierarchyNode;Lcom/linkedin/sdui/data/TrackingTransformer;)Lcom/google/protobuf/GeneratedMessageLite;
```


<a id="a03673cb694a28ab"></a>

## access$prepareStreamActionResponse

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->access$prepareStreamActionResponse(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Lproto/sdui/ActionResponse;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/CloseableRegistry;)V
```


<a id="ba0f385744d8ba29"></a>

## access$recordTreeId

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->access$recordTreeId(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="11b18daa9ba2794e"></a>

## buildCoordinatedScreenRequest

DEX: `classes4.dex`. Return: `proto.sdui.ScreenRequest`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->buildCoordinatedScreenRequest(Ljava/lang/String;Lcom/google/protobuf/Struct;Ljava/util/List;Ljava/util/List;Lproto/sdui/common/RequestMetadata;Lcom/linkedin/android/infra/sdui/SduiRequestInfo;)Lproto/sdui/ScreenRequest;
```


<a id="fde23dd9262a83b3"></a>

## cacheSharedTemplates

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->cacheSharedTemplates(Lcom/google/protobuf/GeneratedMessageLite;)V
```


<a id="31eb184b93427f9a"></a>

## executeActionInBackground

DEX: `classes4.dex`. Return: `kotlinx.coroutines.flow.CallbackFlowBuilder`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->executeActionInBackground(Ljava/lang/String;Ljava/lang/String;Lproto/sdui/ActionRequest;Ljava/lang/String;Lio/opentelemetry/context/ArrayBasedContext;Lcom/linkedin/android/infra/sdui/CloseableRegistry;Lkotlin/jvm/functions/Function2;)Lkotlinx/coroutines/flow/CallbackFlowBuilder;
```


<a id="35d4ff5e485d3f49"></a>

## frontEndContext

DEX: `classes4.dex`. Return: `proto.frontendinfra.RequestContext`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->frontEndContext(Lcom/linkedin/android/infra/sdui/SduiRequestInfo;)Lproto/frontendinfra/RequestContext;
```


<a id="874dc5376b17f870"></a>

## getAppConfig

DEX: `classes4.dex`. Return: `kotlinx.coroutines.flow.CallbackFlowBuilder`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->getAppConfig(Lcom/linkedin/android/infra/sdui/viewmodel/SduiTrackingTransformer;Ljava/lang/String;)Lkotlinx/coroutines/flow/CallbackFlowBuilder;
```


<a id="69f5fddc17f45a29"></a>

## getCacheConfiguration

DEX: `classes4.dex`. Return: `kotlin.Pair`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->getCacheConfiguration(Lcom/google/protobuf/Struct;Ljava/lang/String;)Lkotlin/Pair;
```


<a id="f8f379663b84027d"></a>

## getScreen$default

DEX: `classes4.dex`. Return: `kotlinx.coroutines.flow.SafeFlow`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->getScreen$default(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Ljava/lang/String;Lcom/google/protobuf/Struct;Ljava/util/List;Ljava/util/List;Lproto/sdui/common/RequestMetadata;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/viewmodel/EagerComponentTransformer;Lcom/linkedin/sdui/data/TrackingTransformer;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/SduiRequestInfo;Lcom/linkedin/android/infra/sdui/CloseableRegistry;Ljava/util/List;Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel$$ExternalSyntheticLambda17;I)Lkotlinx/coroutines/flow/SafeFlow;
```


<a id="fc8fc8b8d5d90541"></a>

## getScreenStream

DEX: `classes4.dex`. Return: `kotlinx.coroutines.flow.CallbackFlowBuilder`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->getScreenStream(Ljava/lang/String;Lproto/sdui/ScreenRequest;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Lproto/sdui/common/RequestMetadata;Lcom/linkedin/android/infra/sdui/viewmodel/EagerComponentTransformer;Lcom/linkedin/sdui/data/TrackingTransformer;Lcom/linkedin/android/infra/sdui/CloseableRegistry;Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function2;)Lkotlinx/coroutines/flow/CallbackFlowBuilder;
```


<a id="5d14f29c5f383058"></a>

## knownTemplateIdsForRequest

DEX: `classes4.dex`. Return: `java.util.Set`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->knownTemplateIdsForRequest()Ljava/util/Set;
```


<a id="f9259e22883686ef"></a>

## makeNetworkCall$default

DEX: `classes4.dex`. Return: `kotlinx.coroutines.flow.CallbackFlowBuilder`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->makeNetworkCall$default(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Ljava/lang/String;Ljava/lang/String;Lcom/google/protobuf/GeneratedMessageLite;Ljava/lang/String;Ljava/lang/String;Lkotlin/jvm/functions/Function0;Lproto/sdui/common/RequestMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/sdui/data/ComponentTransformer;Lcom/linkedin/android/litrackingcompose/ui/ViewNameHierarchyNode;Lio/opentelemetry/context/Context;Lcom/linkedin/sdui/data/TrackingTransformer;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function1;IILkotlin/jvm/functions/Function2;I)Lkotlinx/coroutines/flow/CallbackFlowBuilder;
```


<a id="9a05cf6dd3d33818"></a>

## makeStreamingNetworkCall

DEX: `classes4.dex`. Return: `kotlinx.coroutines.flow.Flow`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->makeStreamingNetworkCall(Ljava/lang/String;Ljava/lang/String;Lcom/google/protobuf/GeneratedMessageLite;Ljava/lang/String;Ljava/lang/String;Lkotlin/jvm/functions/Function0;Lproto/sdui/common/RequestMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lkotlin/jvm/functions/Function1;)Lkotlinx/coroutines/flow/Flow;
```


<a id="0096c815b00ee10e"></a>

## primaryThenActionsStream$default

DEX: `classes4.dex`. Return: `kotlinx.coroutines.flow.CallbackFlowBuilder`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->primaryThenActionsStream$default(Lcom/linkedin/android/infra/sdui/repo/SduiRepository;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;Lkotlin/jvm/functions/Function0;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function1;Lkotlin/jvm/functions/Function2;Lkotlin/jvm/functions/Function2;Lkotlin/jvm/functions/Function2;Ljava/lang/String;I)Lkotlinx/coroutines/flow/CallbackFlowBuilder;
```


<a id="6523cba69f2489c1"></a>

## processStates

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->processStates(Ljava/util/List;Ljava/lang/String;Lcom/linkedin/android/infra/sdui/CloseableRegistry;)V
```


<a id="96e0179fcd8f0447"></a>

## setupTracerRequestExtras

DEX: `classes4.dex`. Return: `com.linkedin.android.datamanager.requestextra.RequestExtras`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepository;->setupTracerRequestExtras(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/google/protobuf/GeneratedMessageLite;Ljava/lang/String;)Lcom/linkedin/android/datamanager/requestextra/RequestExtras;
```


<a id="828fd9d9494081c4"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepositoryPerfListenerImpl$1;-><clinit>()V
```


<a id="4c310909202f1d1c"></a>

## onEnd$default

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepositoryPerfListenerImpl;->onEnd$default(Lcom/linkedin/android/infra/sdui/repo/SduiRepositoryPerfListenerImpl;Lcom/linkedin/android/infra/sdui/pem/SduiNetworkRequestKey;ILjava/lang/String;Ljava/util/Map;ZLjava/io/IOException;JLjava/lang/String;Ljava/lang/String;I)V
```


<a id="4d9d71b59e5d7f16"></a>

## onNetworkMetricsTimeout

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepositoryPerfListenerImpl;->onNetworkMetricsTimeout(Lio/opentelemetry/api/trace/Span;)V
```


<a id="9da959f6fe00f021"></a>

## onStart

DEX: `classes4.dex`. Return: `io.opentelemetry.api.trace.Span`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiRepositoryPerfListenerImpl;->onStart(Lcom/linkedin/android/infra/sdui/pem/SduiNetworkRequestKey;Lcom/google/protobuf/GeneratedMessageLite;Lcom/linkedin/android/semaphore/util/NetworkManagerUtil$1;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lio/opentelemetry/context/Context;)Lio/opentelemetry/api/trace/Span;
```


<a id="7afd478501e9d67c"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiStateCacheRepository$getMultipleStateUpdatesFromCache$results$1;-><clinit>()V
```


<a id="d99d8c1a840e3000"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiStateCacheRepository$getStateUpdateFromCache$1;-><clinit>()V
```


<a id="5eaf5f133b9fe90c"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiStateCacheRepository$writeStateUpdateBatchToCache$1;-><clinit>()V
```


<a id="a7e786aa18d55db5"></a>

## writeStateUpdateBatchToCache

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiStateCacheRepository;->writeStateUpdateBatchToCache(Ljava/util/List;Lkotlin/jvm/functions/Function1;)V
```


<a id="3b15d38e2f8a8ed1"></a>

## dedupeStateUpdatesByCacheKey

DEX: `classes4.dex`. Return: `java.util.ArrayList`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiStateCacheRepositoryKt;->dedupeStateUpdatesByCacheKey(Ljava/util/List;)Ljava/util/ArrayList;
```


<a id="df5c1643c6eab124"></a>

## create

DEX: `classes4.dex`. Return: `kotlin.coroutines.Continuation`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiTemplateCacheRepository$persistRawTemplates$1;->create(Ljava/lang/Object;Lkotlin/coroutines/Continuation;)Lkotlin/coroutines/Continuation;
```


<a id="bff9ed6621d5d74d"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiTemplateCacheRepository$persistRawTemplates$1;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="1bbb9eb1227219f3"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiTemplateCacheRepository$persistRawTemplates$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="28f1a69fd99d1e08"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiTemplateCacheRepository$writeBatchAndAwait$2;-><clinit>()V
```


<a id="4948b2fdd24caf4d"></a>

## readRawTemplates

DEX: `classes4.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiTemplateCacheRepository;->readRawTemplates(Ljava/util/Set;)Ljava/util/Map;
```


<a id="21baaaec33afc21d"></a>

## writeBatchAndAwait

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/SduiTemplateCacheRepository;->writeBatchAndAwait(Ljava/util/List;Ljava/util/Collection;Lkotlin/coroutines/jvm/internal/SuspendLambda;)Ljava/lang/Object;
```


<a id="abff02ccbb252d28"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/StreamingExpectationState$dispatchUnsatisfiedActions$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="4af6b3e7c3bac618"></a>

## dispatchUnsatisfiedActions

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/repo/StreamingExpectationState;->dispatchUnsatisfiedActions(Lkotlinx/coroutines/flow/FlowKt__ShareKt$launchSharing$1;Lcom/linkedin/android/infra/presenter/LiveDataFollower$inputs$2;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```


<a id="bd2b7006f25f2c74"></a>

## addCollectionListener

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl$CollectionStateManagerV1;->addCollectionListener(Lcom/linkedin/android/infra/sdui/state/StateKey;Lcom/linkedin/sdui/transformer/state/CollectionStateListener;Lcom/linkedin/android/infra/sdui/CloseableRegistry;)V
```


<a id="cbe6f3cd8f66776e"></a>

## clearCollection

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl$CollectionStateManagerV1;->clearCollection(Lcom/linkedin/android/infra/sdui/state/StateKey;ZLio/opentelemetry/context/Context;)V
```


<a id="95ef7f9a200548c4"></a>

## initializeCollection

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl$CollectionStateManagerV1;->initializeCollection(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/util/ArrayList;Lproto/sdui/components/core/PagingComponentList;ZZLio/opentelemetry/context/Context;Ljava/lang/String;Lproto/frontendinfra/ResponseContext;)V
```


<a id="4825ac213d614c12"></a>

## registerNamespace

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl$CollectionStateManagerV1;->registerNamespace(Lcom/linkedin/android/infra/sdui/state/StateKey;)V
```


<a id="4246b47b02abeaae"></a>

## removeItemFromAllCollections

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl$CollectionStateManagerV1;->removeItemFromAllCollections(Ljava/lang/String;Lio/opentelemetry/context/Context;)V
```


<a id="dd724c2003f6b7c1"></a>

## removeItemFromCollection

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl$CollectionStateManagerV1;->removeItemFromCollection(Lcom/linkedin/android/infra/sdui/state/StateKey;Ljava/lang/String;Lcom/linkedin/sdui/transformer/state/DeleteDirection;Lio/opentelemetry/context/Context;)V
```


<a id="334cb5657d47f7f7"></a>

## removeItemFromNamespace

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl$CollectionStateManagerV1;->removeItemFromNamespace(Ljava/lang/String;Ljava/lang/String;ZLio/opentelemetry/context/Context;)V
```


<a id="60fd0b2370e1b2d5"></a>

## addCollectionListener

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/CollectionStateManagerImpl$CollectionStateManagerV2;->addCollectionListener(Lcom/linkedin/android/infra/sdui/state/StateKey;Lcom/linkedin/sdui/transformer/state/CollectionStateListener;Lcom/linkedin/android/infra/sdui/CloseableRegistry;)V
```


<a id="860d59c1c3b0afdd"></a>

## deleteStates

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/StateManager;->deleteStates(Ljava/util/Set;)V
```


<a id="f3860f0bdc03d55e"></a>

## persistStatesBatch

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/state/StateManager;->persistStatesBatch(Ljava/util/Set;Lkotlin/jvm/functions/Function1;)V
```


<a id="8103dcf20800d9c4"></a>

## validateAndPreloadStates

DEX: `classes4.dex`. Return: `java.util.Set`.

```text
Lcom/linkedin/android/infra/sdui/state/StateManager;->validateAndPreloadStates(Ljava/util/Set;)Ljava/util/Set;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/state/StateStore$Entry;`. See the model inventory for field types.

<a id="765af3ea2220c2ad"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/state/StateStore$$ExternalSyntheticLambda8;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/sdui/viewdata/action/ClearBadgeAction;`. See the model inventory for field types.

<a id="36284978bbddf5ef"></a>

## getStateUpdateFromCache

DEX: `classes4.dex`. Return: `proto.sdui.StateUpdate`.

```text
Lcom/linkedin/android/infra/sdui/state/StateStore;->getStateUpdateFromCache(Lcom/linkedin/android/infra/sdui/state/StateKey;)Lproto/sdui/StateUpdate;
```


<a id="5631771bbb4b4225"></a>

## resolveStateUpdatesForPersist$infra_sdui_viewmodel

DEX: `classes4.dex`. Return: `java.util.List`.

```text
Lcom/linkedin/android/infra/sdui/state/StateStore;->resolveStateUpdatesForPersist$infra_sdui_viewmodel(Ljava/util/Set;)Ljava/util/List;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/state/StateStore$Entry;`, `Lproto/sdui/StateUpdate$Source;`. See the model inventory for field types.

<a id="959fb6135f34f043"></a>

## onAttach$default

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/tracking/FragmentPageTracker;->onAttach$default(Lcom/linkedin/android/infra/sdui/tracking/FragmentPageTracker;Landroidx/fragment/app/Fragment;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;I)V
```


<a id="c123030c0392ea0b"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/utils/DebugToolKt$$ExternalSyntheticLambda13;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/cancellation/PremiumCancelFlowPerks;`, `Lcom/linkedin/android/premium/uam/cancellation/configurable/PremiumCancelFlowComponentViewData$Farewell;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6216381`.

<a id="93d33c0a5e68d014"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/utils/DebugToolKt$$ExternalSyntheticLambda14;->invoke()Ljava/lang/Object;
```


<a id="2c9adcbab6f4f487"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/utils/DebugToolKt$$ExternalSyntheticLambda15;->invoke(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/mynetwork/invitations/InviteePickerFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/video/feed/VideoUseCase;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a426517`.

<a id="2cbfd7cbd78d7020"></a>

## activateScroller

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/utils/TopLevelScrollManager;->activateScroller(Landroidx/compose/foundation/lazy/LazyListState;Lkotlinx/coroutines/CoroutineScope;)V
```


<a id="bd50dd76d7a86f57"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/utils/TopLevelScrollManagerKt$HandleFocusRequest$2$1$invokeSuspend$$inlined$filter$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="13efc5dd0e5407f5"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/utils/UrlUtils;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="5c5e54459c163eaa"></a>

## getWebLinks

DEX: `classes4.dex`. Return: `java.util.ArrayList`.

```text
Lcom/linkedin/android/infra/sdui/utils/UrlUtils;->getWebLinks(Ljava/lang/String;)Ljava/util/ArrayList;
```

Path/URL literals (presence does not prove endpoint use): `http://`.

<a id="bea65123349d13c4"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/view/SduiFragment$$ExternalSyntheticLambda12;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/sdui/viewdata/action/ServerRequestActionViewData;`. See the model inventory for field types.

<a id="6caa16a1786cd3f7"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/viewmodel/PagedListFactoryImpl$addToPagedListAsync$3$invokeSuspend$$inlined$map$1$2$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="ffcd4099d1004412"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel$3;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/infra/sdui/repo/AppConfigScreenLoadingData;`, `Lproto/sdui/components/core/DividerOrientation;`, `Lproto/sdui/components/core/image/ImageScalingType;`, `Lproto/sdui/components/core/image/ImageShape;`, `Lproto/sdui/components/core/layout/CrossAxisAlignment;`, `Lproto/sdui/components/core/layout/MainAxisAlignment;`, `Lproto/sdui/components/core/media/VideoScalingType;`. See the model inventory for field types.

<a id="afaf8c016c61d088"></a>

## invokeSuspend

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel$5;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/forms/FormButtonViewData;`, `Lcom/linkedin/android/hiring/promote/JobPromotionAggregateResponse;`, `Lcom/linkedin/android/hiring/promote/JobPromotionPricingTierBaseFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OpenToHiringPhotoFrameResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPosting;`, `Lcom/linkedin/sdui/viewdata/audio/AudioSingleViewData;`, `Lproto/sdui/components/core/media/PlaybackMode;`. See the model inventory for field types.

<a id="2c8ace90db2547a6"></a>

## onRefresh

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel$_screenLiveData$1;->onRefresh()Landroidx/lifecycle/LiveData;
```


<a id="5d85c95fcfa1c661"></a>

## fetchNavigationToNestedDestination

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel;->fetchNavigationToNestedDestination(Ljava/lang/String;Ljava/lang/String;Ljava/util/List;Ljava/lang/String;Lcom/google/protobuf/Struct;Ljava/util/List;Ljava/lang/Boolean;)V
```


<a id="8cc417ef3ff1b51f"></a>

## fetchScreenDestinationContent

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel;->fetchScreenDestinationContent(Ljava/util/ArrayList;Ljava/lang/String;Lcom/google/protobuf/Struct;Ljava/util/List;Lproto/sdui/common/RequestMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="500a00a266252ebd"></a>

## getAction

DEX: `classes4.dex`. Return: `kotlinx.coroutines.flow.Flow`.

```text
Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel;->getAction(Lproto/sdui/actions/core/ServerRequest;ZLproto/sdui/common/RequestMetadata;Lcom/linkedin/android/litrackingcompose/ui/ViewNameHierarchyNode;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/util/Map;)Lkotlinx/coroutines/flow/Flow;
```


<a id="992154511ca83911"></a>

## handleRealtimeConnectAction

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/sdui/viewmodel/SduiViewModel;->handleRealtimeConnectAction(Lcom/linkedin/android/architecture/data/Resource;Lproto/frontendinfra/ResponseContext;)V
```

Model declarations: `Lcom/linkedin/android/infra/sdui/RealtimeActionResponseContextWrapper;`. See the model inventory for field types.

<a id="390844cad31679b1"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/ChameleonCreateConfigListFragment$$ExternalSyntheticLambda9;->onClick(Landroid/content/DialogInterface;I)V
```


<a id="a27c98099038405f"></a>

## onClick

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/ChameleonUtil$$ExternalSyntheticLambda0;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/hiring/promote/JobPromotionAggregateResponse;`, `Lcom/linkedin/android/hiring/promote/JobPromotionBudgetCardViewData;`, `Lcom/linkedin/android/hiring/promote/JobPromotionPricingTierBaseFeature;`, `Lcom/linkedin/android/hiring/promote/JobPromotionPricingTierBottomCardViewData;`, `Lcom/linkedin/android/hiring/shared/HiringJobSummaryCardViewData;`, `Lcom/linkedin/android/hiring/shared/HiringPhotoFrameVisibilityViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/JobBudgetRecommendation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobDynamicUpsell;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobFeatureBudget;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobInstantMatchForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobInstantMatchForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OnlineJobsFeatureData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OpenToHiringPhotoFrameResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingTrustReview;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingTrustReviewStatus;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobProductType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/merged/gen/common/MoneyAmount;`. See the model inventory for field types.

<a id="d0cf201f2e244e50"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository$1;-><init>(Lcom/linkedin/android/hiring/JobPostingRepository;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="f40b8781ad6779e1"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/infra/lix/LixHelper;Ljava/util/Map;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)V
```


<a id="5010a8454c86b7e5"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository$1;-><init>(Lcom/linkedin/android/mynetwork/invitations/InvitationActionsRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInviterUnionForWrite;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lorg/json/JSONObject;Landroidx/collection/ArrayMap;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="ad9b0e408b0ed540"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository$1;-><init>(Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/TrackingContextForInput;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="4bc3f078152be880"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository$1;-><init>(Lcom/linkedin/android/sharing/framework/WritingAssistantRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModelForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/RefineMode;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="bed496db56f5218f"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository$1;-><init>(Lcom/linkedin/android/trust/reporting/ReportingFormPageRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/ArrayList;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/semaphore/ContentSource;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d7e7d68cd3ed7730"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `blockeeUrn` | `toString(register:v10)` | Unknown |
| `currentInputs` | `toFormElementInputForInputList(register:v9)` | Unknown |
| `entityUrn` | `toString(register:v8)` | Unknown |
| `contentSource` | `register:v7` | Unknown |
| `contentAuthorUrn` | `register:v6` | Unknown |
| `domainUrn` | `register:v2` | Unknown |
| `input` | `register:v7` | Unknown |
| `refineMode` | `register:v6` | Unknown |
| `sessionId` | `register:v8` | Unknown |
| `nonMemberActorUrn` | `register:v9` | Unknown |
| `redeemType` | `register:v8` | Unknown |
| `coupon` | `register:v7` | Unknown |
| `customKey` | `register:v10` | Unknown |
| `encryptedData` | `register:v9` | Unknown |
| `trackingContext` | `register:v6` | Unknown |

Central routes: `GROWTH_DASH_INVITATIONS`.
Persisted queries: `voyagerContentcreationDashWritingAssistant.64e866d0433e1bcce86a1f764ef1b85f`, `voyagerPremiumDashPremiumRedeemFlow.846d59fe43390c7348c76cee3fd0142d`, `voyagerTrustDashContentReportingForm.8be2393b9814098acb70d8111fa219ff`.
Response fields: `doBlockEntityAndSubmitReportingFormTrustDashContentReportingForm`, `doRefineContentcreationDashWritingAssistant`, `premiumDashPremiumRedeemFlowByRedeemTypeV2`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/WritingAssistantContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/redeem/PremiumRedeemFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/GenericInviterUnionForWrite;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationContextUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/PageContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/MultiStepFormPage;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="d125f49de0cb1733"></a>

## buildLegoRoute

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository;->buildLegoRoute(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;
```

Central routes: `GROWTH_PAGE_CONTENT_DASH`.

<a id="e28df8d99f293126"></a>

## fetchLegoPageContent

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/segment/LegoRepository;->fetchLegoPageContent(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Ljava/lang/String;Landroidx/collection/ArrayMap;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="1798275c9e00320c"></a>

## onTrackImpression

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoTrackingPublisher$PromoImpressionHandler;->onTrackImpression(Lcom/linkedin/android/litrackinglib/viewport/ImpressionData;Landroid/view/View;Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Central routes: `LEGO_DASH_WIDGET_IMPRESSION`.
Model declarations: `Lcom/linkedin/android/infra/segment/LegoTrackingPublisher$PromoImpressionHandler;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/LegoWidgetImpressionEvent$Builder;`. See the model inventory for field types.

<a id="a37a0d9d3f25e56c"></a>

## sendActionEvent$1

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoTrackingPublisher;->sendActionEvent$1(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;Z)V
```

Central routes: `LEGO_DASH_WIDGET_ACTION`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/LegoWidgetActionEvent$Builder;`. See the model inventory for field types.

<a id="3c6343cc785d96e3"></a>

## sendActionEvent

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoTrackingPublisher;->sendActionEvent(Ljava/lang/String;)V
```

Central routes: `LEGO_DASH_WIDGET_ACTION`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/LegoWidgetActionEvent$Builder;`. See the model inventory for field types.

<a id="1321509730ee1a10"></a>

## sendLegoTrackingEvent

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoTrackingPublisher;->sendLegoTrackingEvent(Lcom/linkedin/android/infra/shared/Routes;Lcom/linkedin/data/lite/RecordTemplate;)V
```


<a id="675b4286c747faf7"></a>

## sendWidgetImpressionEvent

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/LegoTrackingPublisher;->sendWidgetImpressionEvent(Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/WidgetVisibility;Z)V
```

Central routes: `LEGO_DASH_WIDGET_IMPRESSION`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/LegoWidgetImpressionEvent$Builder;`. See the model inventory for field types.

<a id="367ffef2334feef1"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/segment/SegmentPickerFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/segment/ChameleonRepository;Landroidx/work/WorkManager;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Ljava/lang/String;)V
```

Persisted queries: `voyagerSegmentsDashChameleonSegment.1de526acedae678b11009938016399df`.
Response fields: `segmentsDashChameleonSegmentBySegmentByUser`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/chameleon/ChameleonSegment;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="1b16d3f923205525"></a>

## invokeFlow

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/semaphore/BlockEntityInvokerHelper;->invokeFlow(Landroidx/fragment/app/FragmentManager;Lcom/linkedin/android/semaphore/api/ResponseListener;Ljava/lang/String;Lcom/linkedin/security/android/ContentSource;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```

Path/URL literals (presence does not prove endpoint use): `/trust/block-confirmation-screen-info`.

<a id="4f2eb350c6724f34"></a>

## invokeFlowInternal

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/semaphore/ReportEntityInvokerHelper;->invokeFlowInternal(Landroidx/fragment/app/FragmentManager;Lcom/linkedin/android/semaphore/api/ResponseListener;Lcom/linkedin/security/android/ContentSource;Ljava/lang/String;Lcom/linkedin/android/infra/ui/GridImageLayoutEntityConfig;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;ILcom/linkedin/android/tracking/v2/event/PageInstance;ZLjava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `/psettings/flagging-menu`, `/trust/report-landing-screen`.

<a id="82c9939ab8d25033"></a>

## getRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/infra/settings/MySettingsRefreshQueryProvider;->getRequest(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```


<a id="3606e3b707e829bb"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/settings/MySettingsRepositoryImpl$update$1;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/JsonModel;)V
```


<a id="3c4010c9769ce734"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/settings/MySettingsRepositoryImpl$update$1;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="ee9fb74b612b8e74"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/infra/settings/MySettingsRepositoryImpl$update$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `MY_NETWORK_CONNECT_DASH`, `SETTINGS_DASH`.
Model declarations: `Lcom/linkedin/android/infra/settings/MySettingsRepositoryImpl$update$1;`. See the model inventory for field types.

<a id="a117424294748392"></a>

## update

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/settings/MySettingsRepositoryImpl;->update(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/MySettings;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/MySettings;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="89f413f76a3dab40"></a>

## writeToCache

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/settings/MySettingsRepositoryImpl;->writeToCache(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/MySettings;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/MySettings;`. See the model inventory for field types.

<a id="d0c9c277f6ef806d"></a>

## submit

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shake/VoyagerShakeDelegate;->submit(Landroid/app/Activity;Lcom/linkedin/android/shaky/Result;)V
```

Model declarations: `Lproto/sdui/Screen$Builder$$ExternalSyntheticLambda0;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://client-debugging.corp.linkedin.com/#/?application=voyager-android&query=`, `https://linkedin.atlassian.net/issues/?jql=text%20~%20`.

<a id="72c7143dffc9d4ab"></a>

## invoke

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/shaky/ShakyMarkupEditorKt$$ExternalSyntheticLambda19;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/ads/attribution/UnifiedSponsoredMetadata;`, `Lcom/linkedin/android/messaging/report/ReportableSdkFeature;`, `Lcom/linkedin/android/messaging/toolbar/MessagingToolbarViewData;`, `Lcom/linkedin/android/messenger/data/model/ConversationItem;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/marketplaces/servicespage/ServicesPageView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/discovery/DiscoveryMetadata;`, `Lcom/linkedin/android/pegasus/gen/messenger/MessagingParticipant;`. See the model inventory for field types.

<a id="689fa8d2aaba5e0d"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/AppUpgradeForDynamicFeatures$1;->onClick(Landroid/content/DialogInterface;I)V
```

Path/URL literals (presence does not prove endpoint use): `https://play.google.com/store/apps/details?id=`.

<a id="049d8a124c65c9a8"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/ErrorPageItemModel$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedEntityType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/packagerecommendations/RecommendedPackage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/lego/ActionCategory;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/130330`.

<a id="f95863682188da19"></a>

## saveImageToMediaStore

DEX: `classes4.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/infra/shared/ImageFileUtilsImpl;->saveImageToMediaStore(Landroid/content/Context;)Landroid/net/Uri;
```


<a id="f529cc9139edfc80"></a>

## getLearningPlayStoreUrl

DEX: `classes4.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/infra/shared/LearningUrlUtils;->getLearningPlayStoreUrl(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Landroid/net/Uri;
```

Path/URL literals (presence does not prove endpoint use): `https://play.google.com/store/apps/details?id=`.

<a id="d073b8aadb2072db"></a>

## onResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/MemberUtilImpl$$ExternalSyntheticLambda0;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/MySettings;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/VideoAutoPlaySetting;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="417df22d60ba1bd8"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/MemberUtilImpl$$ExternalSyntheticLambda5;->run()V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`. See the model inventory for field types.

<a id="908812ad802a8527"></a>

## safeModelUpdated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/MemberUtilImpl$2;->safeModelUpdated(Lcom/linkedin/data/lite/DataTemplate;)V
```

Central routes: `ME`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/voyager/common/Me;`. See the model inventory for field types.

<a id="7b549612d0269dde"></a>

## loadMeFromNetwork

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/MemberUtilImpl;->loadMeFromNetwork()V
```

Persisted queries: `voyagerIdentityDashProfiles.7186fe864099dc0343c4b65e736363e9`.
Response fields: `identityDashProfilesByMe`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="8c7c3bd15234cd24"></a>

## loadMySettings

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/MemberUtilImpl;->loadMySettings()V
```


<a id="343b5359fd7bbc7b"></a>

## getIdFromListHeader

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/shared/RestliUtils;->getIdFromListHeader(Ljava/util/Map;)Ljava/lang/String;
```


<a id="f0855cca779bda6d"></a>

## $values

DEX: `classes3.dex`. Return: `com.linkedin.android.infra.shared.Routes[]`.

```text
Lcom/linkedin/android/infra/shared/Routes;->$values()[Lcom/linkedin/android/infra/shared/Routes;
```

Central routes: `AD_CHOICE`, `AMBRY_UPLOAD_URLS`, `APP_ACTIVATION_ENCRYPTION`, `ASSESSMENTS_BY_CATEGORY`, `BASIC_LOCATION`, `BIRTHDAY_SPLASH`, `CANDIDATE_INTEREST_MEMBER`, `CAREER_EXPERTS_RATE_AND_REVIEW_FORM_RESPONSE`, `CHAMELEON_CONFIG`, `CHAMELEON_SEGMENTS`, `CHECKPOINT_CHALLENGESV3`, `CHECKPOINT_SESSION_UPGRADE`, `COMPANY`, `COMPANY_CAREER_PAGE_SETTINGS`, `COMPANY_DASH`, `COMPANY_DASH_LANDING_PAGE`, `COMPANY_DECO`, `COMPANY_RECOMMENDATIONS`, `COMPANY_TARGETED_CONTENT`, `COMPANY_VIEW`, `COMPANY_WORKPLACE_POLICY`, `CONNECTIONS_DASH`, `CONNECTIONS_SUMMARY`, `CONTENT_CREATION`, `CONTENT_CREATION_CONTAINERS`, `CONTENT_CREATION_DASH`, `CONTENT_CREATION_DASH_CONTAINERS`, `CONTENT_CREATION_DASH_EXTERNAL_URL_PREVIEW`, `CONTENT_CREATION_DASH_GUIDER_PROMPTS`, `CONTENT_CREATION_DASH_TRANSACTIONAL_ACTIONS`, `CONTENT_CREATION_MEDIA_ASSET_STATUS_V2`, `CONTENT_CREATION_SHAREBOX_INITIATION`, `COUNTRY`, `DASHBOARD`, `DASH_JOB_APPLICATIONS`, `DASH_JOB_APPLICATION_MANAGEMENT_SETTINGS`, `DASH_JOB_EMPLOYMENT_STATUSES`, `DASH_JOB_OPEN_TO_HIRING_SHOW_CASE`, `DASH_JOB_POSTING_FLOW_ELIGIBILITY`, `DASH_JOB_WORKPLACE_TYPE`, `DASH_MEDIA_TRANSCRIPTS`, `DASH_NEWS_RUNDOWN`, `DASH_NEWS_STORYLINES`, `DASH_TOP_CARD_LIVE_VIDEO`, `DASH_UNDERAGE_CHECK`, `DASH_VIDEO_PLAY_META_DATA`, `DISCOVER_LANDING_STORY`, `EMAIL`, `FEED`, `FEED_ATTACHMENTS`, `FEED_COMMENTS`, `FEED_CONTENT_TOPIC_DATA`, `FEED_DASH_COMMENT_SUPPLEMENT`, `FEED_DASH_DYNAMIC_POLL_VOTES`, `FEED_DASH_FEEDBACK_FORM`, `FEED_DASH_LEAD_GEN_FORM`, `FEED_DASH_MINI_UPDATES`, `FEED_DASH_NAV_UPSELLS`, `FEED_DASH_SAVE_STATES`, `FEED_FEATURE_ACTION`, `FEED_FOLLOWING_STATES_DASH`, `FEED_HIDE_POST`, `FEED_HITS`, `FEED_IDENTITY_MODULE`, `FEED_INTEREST_UPDATES_V2`, `FEED_LEAD_GEN_FORM`, `FEED_NORMCOMMENTS`, `FEED_PACKAGE_RECOMMENDATIONS`, `FEED_POLL`, `FEED_POLL_SUMMARY`, `FEED_POLL_VOTE_DASH`, `FEED_REPOSTS`, `FEED_RICH_RECOMMENDATIONS`, `FEED_SAVED_ITEMS`, `FEED_SAVED_ITEMS_FILTERS`, `FEED_SAVE_STATES_DASH`, `FEED_SHARES`, `FEED_SOCIAL`, `FEED_SOCIAL_DASH_NORM_COMMENTS`, `FEED_SOCIAL_DASH_SOCIAL_DETAILS`, `FEED_TAGGED_ENTITIES`, `FEED_TOPICS`, `FEED_TRANSLATION`, `FEED_UPDATES_V2`, `FEED_UPDATES_V2_ACTIONS`, `FEED_UPDATES_V2_DEBUG`, `FEED_UPDATE_ACTIONS`, `FEED_URL_PREVIEW`, `FILE_UPLOAD_TOKEN`, `FLAVORED_JOB_RECOMMENDATIONS`, `GEO`, `GLOBAL_ALERTS`, `GLOBAL_ALERTS_ACTION`, `GOALS_DASH`, `GRAPHQL`, `GROUPS_ADMIN_SETTINGS`, `GROUPS_DASH`, `GROUPS_DASH_GROUP_PROMOTIONS`, `GROUPS_DASH_MEMBERSHIPS`, `GROUPS_DASH_POST_PINS`, `GROUPS_RECOMMENDATIONS`, `GROUPS_UPDATES_V2`, `GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTIONS`, `GROWTH_DASH_COMMUNITY_INVITEE_SUGGESTION_STATUS`, `GROWTH_DASH_COMMUNITY_INVITER_STATISTICS`, `GROWTH_DASH_INVITATIONS`, `GROWTH_ONBOARDING_HANDLES_DASH`, `GROWTH_ONBOARDING_ONBOARDING_INSIGHTS_DASH`, `GROWTH_PAGE_CONTENT_DASH`, `GUIDED_EDIT_FLOWS`, `GUIDED_EDIT_STANDARDIZATION`, `HIRING_APPLICATIONS`, `HIRING_DASH_JOB_POSTING_NEXT_BEST_ACTION`, `HIRING_DASH_ONLINE_JOB_FULFILLMENTS`, `HIRING_DASH_ORGANIZATION_EMAIL_VERIFICATION`, `HIRING_DASH_ORGANIZATION_MEMBER_VERIFICATION`, `HIRING_INVITE_HIRING_PARTNERS`, `HIRING_JOB_POSTING_PREFILL`, `HIRING_OPEN_TO_PHOTO_FRAME_RESPONSE`, `HIRING_ORGANIZATION_MEMBER_VERIFICATIONS`, `HIRING_TEAM_LIST`, `IDENTITY_NORMALIZED_PROFILES`, `IDENTITY_PROFILES`, `IDENTITY_PROFILE_ACTIONS_V2`, `IDENTITY_PROFILE_UPDATES_V2`, `INLAY`, `JOB`, `JOBS_ASSESSMENT_CANDIDATE_QUALIFICATION_FORM`, `JOBS_BADGING`, `JOBS_COLLECTION_SUBSCRIPTIONS`, `JOBS_DASH_AMBRY_UPLOAD_URLS`, `JOBS_DASH_JOB_POSTING`, `JOBS_DASH_JOB_SEEKER_PREFERENCES`, `JOBS_DASH_ONSITE_APPLY_APPLICATION`, `JOBS_DASH_POST_APPLY_PROMO`, `JOBS_DASH_POST_APPLY_PSQ_SUBMISSION`, `JOBS_DASH_SHARE_PROFILE_WITH_POSTER`, `JOBS_EASY_APPLY_FORMS`, `JOBS_HOME_FEED`, `JOBS_HOME_TEMPLATES`, `JOBS_JOB_ALERTS`, `JOBS_JOB_POSTINGS`, `JOBS_POST_APPLY_PROMO`, `JOBS_SEARCH_HITS_DASH`, `JOBS_SUPERTITLE`, `JOBS_WORKPLACE_TYPE`, `JOB_ACTIVITIES`, `JOB_ACTIVITY_CARDS`, `JOB_ALERT_CREATE_ELIGIBILITIES`, `JOB_APPLICANT_INSIGHTS`, `JOB_APPLICATIONS`, `JOB_APPLICATIONS_RATING_BULK`, `JOB_BUDGETS`, `JOB_BUDGET_FORECAST`, `JOB_BUDGET_RECOMMENDATIONS`, `JOB_DASH_CANDIDATE_REJECTION_RECORD`, `JOB_EMPLOYMENT_STATUSES`, `JOB_HIRING_REJECTION_RECORD`, `JOB_MEMBER_RESUME`, `JOB_POSTINGS`, `JOB_POSTING_CREATE_ELIGIBILITY`, `JOB_POSTING_FLOW_ELIGIBILITY`, `JOB_POSTING_REFERRALS`, `JOB_PUBLIC_TRANSIT`, `JOB_RECOMMENDATIONS`, `JOB_RELEVANCE_FEEDBACK`, `JOB_RELEVANCE_FEEDBACK_DASH`, `JOB_SALARY_INFO`, `JOB_SALARY_INSIGHTS`, `JOB_SEARCH`, `JOB_SEEKER_PREFERENCES`, `JOB_SEEKER_SAVED_ANSWERS`, `JOB_SEMANTIC_SEARCH`, `JYMBII`, `LANGUAGE_SELECTION`, `LAUNCHPAD_CARD_V2`, `LAUNCH_ALERT`, `LEARNING_COURSES`, `LEARNING_PATHS`, `LEARNING_REVIEWS`, `LEGO_DASH_PAGE_IMPRESSION`, `LEGO_DASH_WIDGET_ACTION`, `LEGO_DASH_WIDGET_IMPRESSION`, `LIVE_VIDEO_COMMENT_MUTE_TOGGLE`, `LIVE_VIDEO_UPDATES`, `LIX`, `LOCAL_SKILL_EXPERT_SUGGESTIONS`, `MARKETING_SOLUTIONS_PROMOTION_TEMPLATE`, `MARKETPLACES_DASH_GENERIC_REQUESTS_FOR_PROPOSALS`, `MARKETPLACES_DASH_REVIEW_INVITATION_FORM`, `MARKETPLACES_ENGAGEMENT`, `MARKETPLACES_MARKETPLACE_REVIEWS`, `MARKETPLACES_PROJECT_DETAILS`, `MARKETPLACES_PROJECT_MESSAGE_CARDS`, `MARKETPLACES_PROJECT_PROPOSALS`, `MARKETPLACES_PROPOSAL_SUBMISSION_FORM`, `MARKETPLACES_REVIEW_INVITATION_CARDS`, `MARKETPLACES_SERVICES_MEDIA_SECTIONS`, `MARKETPLACES_SERVICES_PAGES_FORM`, `MARKETPLACES_SERVICE_QUESTIONNAIRE`, `ME`, `MEDIA_ASSETS`, `MEDIA_ASSETS_SCAN_STATUS_DASH`, `MEDIA_ASSET_STATUS`, `MEDIA_ASSET_STATUS_DASH`, `MEDIA_ASSET_STATUS_V2`, `MEDIA_OVERLAY`, `MEDIA_UPLOAD_METADATA`, `MEDIA_UPLOAD_METADATA_DASH`, `MEMBER_EMAIL_ADDRESS`, `MESSAGING_CONVERSATIONS`, `MESSAGING_CONVERSATION_ACCESS_CODE_PREVIEWS`, `MESSAGING_DASH_AWAY_STATUS`, `MESSAGING_DASH_BADGING`, `MESSAGING_DASH_NUDGE`, `MESSAGING_DASH_SALE_MESSAGING`, `MESSAGING_DASH_SECONDARY_INBOX`, `MESSAGING_DASH_SPONSORED_MESSAGING`, `MESSAGING_DASH_THIRD_PARTY_MEDIA`, `MESSAGING_PRESENCE_STATUSES`, `MESSAGING_SETTINGS`, `MESSAGING_THIRD_PARTY_MEDIA`, `MESSAGING_VIDEO_MEETING`, `MESSAGING_VIDEO_MEETING_PROVIDER_AUTH_INFO`, `ME_FEED_CARDS`, `ME_FEED_HEADER`, `ME_WVMP_CARDS`, `MINIPROFILE`, `MULTI_PHOTO_CREATE`, `MUPLD`, `MUPLD_ATTACHMENT`, `MUPLD_JOB_APPLICATION_RESUME`, `MUX`, `MY_NETWORK_CONNECTIONS`, `MY_NETWORK_CONNECTION_INSIGHTS`, `MY_NETWORK_CONNECT_DASH`, `MY_NETWORK_START_DATE_PROMO`, `NEW_TO_VOYAGER`, `NEXT`, `NOTIFICATIONS_DASH_BADGING_ITEM_COUNTS`, `NOTIFICATION_BADGING`, `NOTIFICATION_CARDS_DASH`, `NOTIFICATION_EDGE_SETTING`, `NOTIFICATION_SETTINGS_DASH`, `ONBOARDING_FIRSTLINE`, `ONBOARDING_STEP_DASH`, `ONBOARDING_STEP_FLOW`, `OPEN_TO_AUDIENCE_BUILDER_FORM`, `OPEN_TO_WORK_FORM_ELEMENT_INPUT`, `ORGANIZATION_ADMINISTRATORS_DASH`, `ORGANIZATION_COMPANIES`, `ORGANIZATION_DASH_ORGANIZATIONAL_PAGE_FOLLOW`, `ORGANIZATION_DASH_SUGGESTIONS`, `ORGANIZATION_FEATURED_CONTENT_CAROUSELS`, `ORGANIZATION_JOBS`, `ORGANIZATION_PRODUCT_MARKETPLACE_REVIEW_FORM`, `ORGANIZATION_PRODUCT_MICRO_SURVEY`, `ORGANIZATION_SCHOOL_V2`, `PAGES_MESSAGING_INBOX_UPDATE`, `PAGES_RESTRICTION_DELETE`, `PARTICIPATE_REACTIONS_DASH`, `PREMIUM_CANCELLATION_FLOW`, `PREMIUM_CANCELLATION_SURVEY`, `PREMIUM_CANCELLATION_WINBACK`, `PREMIUM_CHOOSERFLOW`, `PREMIUM_COMPANY_INSIGHTS_CARD`, `PREMIUM_DASH_ANALYTICS_CARD`, `PREMIUM_DASH_ANALYTICS_EXPORT`, `PREMIUM_DASH_ANALYTICS_OBJECT`, `PREMIUM_DASH_GIFTING_COUPON_DATA`, `PREMIUM_DASH_INTERVIEW_LEARNING_CONTENT`, `PREMIUM_DASH_INTERVIEW_PREP_WELCOME_MODAL`, `PREMIUM_DASH_INTERVIEW_REVIEWER_RECOMMENDATIONS`, `PREMIUM_DASH_QUESTIONS`, `PREMIUM_DASH_QUESTION_RESPONSES`, `PREMIUM_DASH_SUBSCRIPTION_CHECKOUT`, `PREMIUM_DASH_WELCOME_FLOW_CARDS`, `PREMIUM_INSIGHTS`, `PREMIUM_INTERVIEW_CATEGORIES`, `PREMIUM_JOB_APPLICANT_INSIGHTS_DASH`, `PREMIUM_LEARNING`, `PREMIUM_NOTIFICATION_SETTING_GROUPS`, `PREMIUM_PROFINDER_GENERIC_REQUESTS_FOR_PROPOSALS`, `PREMIUM_PROFINDER_PROMO`, `PREMIUM_PROFINDER_QUESTIONNAIRE`, `PREMIUM_PROFINDER_RELATEDSERVICES`, `PREMIUM_PROFINDER_REQUEST_FOR_PROPOSALS`, `PREMIUM_PROFINDER_SERVICE_CATEGORIES`, `PREMIUM_PURCHASE_INTENTS_SURVEY`, `PREMIUM_QUESTIONS`, `PREMIUM_QUESTION_RESPONSES`, `PREMIUM_REDEEM_FLOW`, `PREMIUM_REFERRALS_FLOW`, `PREMIUM_SURVEY`, `PREMIUM_SURVEY_FLOW`, `PREMIUM_UPSELL`, `PRIVACY_SETTINGS`, `PROFESSIONAL_EVENTS_DASH`, `PROFESSIONAL_EVENTS_V2`, `PROFESSIONAL_EVENT_DASH_MANAGE_PARTICIPANTS`, `PROFESSIONAL_EVENT_DASH_ORGANIZERS`, `PROFILE`, `PROFILE_COMPLETION_METER`, `PROFILE_DASH`, `PROFILE_DASH_EDUCATIONS`, `PROFILE_DASH_EMPLOYMENT_TYPES`, `PROFILE_DASH_GEO`, `PROFILE_DASH_NEXT_BEST_ACTION`, `PROFILE_DASH_PHOTO_FRAMES`, `PROFILE_DASH_POSITIONS`, `PROFILE_DASH_PROFILE_CARDS`, `PROFILE_DASH_PROFILE_COMPONENTS`, `PROFILE_DASH_PROFILE_FEATURED_ITEM_CARDS`, `PROFILE_DASH_PROFILE_PAGED_LIST_COMPONENTS`, `PROFILE_DASH_RECOMMENDATIONS`, `PROFILE_DASH_RECOMMENDATION_REQUEST`, `PROFILE_DASH_SELF_IDENTIFICATION`, `PROFILE_DASH_SELF_IDENTIFICATION_SWITCH_CONTROLS`, `PROFILE_DASH_SKILLS`, `PROFILE_DASH_TREASURY_MEDIA`, `PROFILE_ENDORSEMENTS`, `PROFILE_IN_APP_EDUCATION`, `PROFILE_SKILL_INSIGHT`, `PROPS_APPRECIATION_CREATE`, `PROPS_APPRECIATION_TEMPLATE`, `PROPS_HOME_CARDS`, `PSETTINGS_GROUP`, `PUBLISHING_CONTENT`, `PUBLISHING_CONTENT_SERIES`, `PUBLISHING_CONTENT_SERIES_UPDATES_V2`, `PUBLISHING_CONTRIBUTING_STATE_ACTION`, `PUBLISHING_DASH_CONTENT_SERIES`, `PUBLISHING_DASH_SERIES_SUBSCRIBERS`, `PUBLISHING_SUBSCRIBE_ACTION`, `PUSH_REGISTRATION`, `RATE_THE_APP_FEEDBACK`, `RECENT_JOB_SEARCHES`, `RECENT_JOB_SEARCHES_DASH`, `RECOMMENDED_ASSESSMENTS`, `RELATIONSHIPS_COHORTS`, `RELATIONSHIPS_DASH_COHORTS`, `RELATIONSHIPS_DASH_DISCOVERY`, `RELATIONSHIPS_DASH_INVITATIONS_SUMMARY`, `RELATIONSHIPS_DASH_INVITATION_ACCEPTANCE_NOTIFICATION_CARDS`, `RELATIONSHIPS_DISCOVERY`, `RELATIONSHIPS_INVITATION_VIEWS`, `RELATIONSHIPS_MYNETWORK_NOTIFICATIONS`, `RELATIONSHIPS_PEOPLE_YOU_MAY_KNOW`, `SAME_NAME_DIRECTORY`, `SAVE_PROSPECT_IN_SMALL_BUSINESS`, `SCALABLE_NAV`, `SCHEDULED_CONTENT_DASH_VIEWER_STATE`, `SCHEDULE_POST_DETAIL`, `SCHEDULE_POST_SHARE_PREVIEWS`, `SCREENING_QUESTION_RECOMMENDATIONS`, `SCREENING_QUESTION_SETTINGS`, `SCREENING_QUESTION_TALENT_QUESTION`, `SCREENING_QUESTION_TEMPLATE`, `SCREENING_QUESTION_TEMPLATE_PARAMETER_TYPEAHEAD`, `SEARCH_APPEARANCES`, `SEARCH_DASH_ALERT`, `SEARCH_DASH_HISTORY`, `SEARCH_DASH_HOME`, `SECURE_MUX`, `SETTINGS_DASH`, `SKILL_ASSESSMENT_ATTEMPT_REPORTS`, `SKILL_ASSESSMENT_QUESTION`, `SKILL_ASSESSMENT_RECOMMENDED_JOBS_INFINITE`, `SKILL_ASSESSMENT_SHAREABLE_ENTITIES`, `SKILL_DEMONSTRATION_SUBMIT_RESPONSE`, `SKILL_MATCH_SEEKER_INSIGHT`, `STATE`, `SUGGESTED_ENDORSEMENT`, `SUGGESTED_POSTS`, `SUGGESTED_ROUTES`, `TREASURY_URL_PREVIEW`, `TRUST_DASH_CONTENT_REPORTING_FORM`, `VERIFY_PASSWORD_STRENGTH`, `VIDEO_ASSESSMENT`, `VIDEO_ASSESSMENT_DASH`, `VIDEO_ASSESSMENT_SUBMIT`, `VIDEO_ASSESSMENT_SUBMIT_DASH`, `VIDEO_INTRO_INVITE`, `VIDEO_INTRO_QUESTIONS`, `VIDEO_INTRO_QUESTIONS_DASH`, `VIDEO_STORIES`, `WRITING_ASSISTANT_GENERATE_TEXT`.

<a id="862d879097791a33"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/Routes;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `/checkpoint/challengesV3`, `/psettings/group`.

<a id="c5b95c0840c659ed"></a>

## buildRouteForId

DEX: `classes3.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/infra/shared/Routes;->buildRouteForId(Ljava/lang/String;)Landroid/net/Uri;
```


<a id="9170f997c3cddf5a"></a>

## buildUponRoot

DEX: `classes3.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/infra/shared/Routes;->buildUponRoot()Landroid/net/Uri;
```

Path/URL literals (presence does not prove endpoint use): `/voyager/api/`.

<a id="e0cf0a4a61282319"></a>

## values

DEX: `classes3.dex`. Return: `com.linkedin.android.infra.shared.Routes[]`.

```text
Lcom/linkedin/android/infra/shared/Routes;->values()[Lcom/linkedin/android/infra/shared/Routes;
```


<a id="96de3a02549179f2"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/shared/UrlUtils;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`.

<a id="3402551af8bf2391"></a>

## addHttpPrefixIfNecessary

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/infra/shared/UrlUtils;->addHttpPrefixIfNecessary(Ljava/lang/String;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `http://`.

<a id="328eb9dc81047399"></a>

## fetchUpdates

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/infra/tos/ToSHttpNetwork;->fetchUpdates(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```


<a id="9d57fd78fcef9d47"></a>

## onError

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/tos/ToSHttpNetwork;->onError(Ljava/io/IOException;)V
```


<a id="fca718630d423155"></a>

## onFailure

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/tos/ToSHttpNetwork;->onFailure(ILjava/lang/Object;Ljava/util/Map;Ljava/io/IOException;)V
```


<a id="7b6c4da664636580"></a>

## onFailure

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/tos/ToSHttpNetwork;->onFailure(I[BLjava/util/Map;Ljava/io/IOException;)V
```


<a id="a93067c1f3ac596d"></a>

## onSuccess

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/tos/ToSHttpNetwork;->onSuccess(ILjava/lang/Object;Ljava/util/Map;)V
```


<a id="f4adc3669ff8e8ea"></a>

## parseErrorResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/tos/ToSHttpNetwork;->parseErrorResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="4e8b65fc55a9b3f2"></a>

## parseSuccessResponse

DEX: `classes4.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/infra/tos/ToSHttpNetwork;->parseSuccessResponse(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/Object;
```


<a id="b073d7055821150a"></a>

## newIntent

DEX: `classes4.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/infra/ui/AndroidShareViaIntent;->newIntent(Landroid/content/Context;Lcom/linkedin/android/infra/BundleBuilder;)Landroid/content/Intent;
```


<a id="08c3a5613205f8a1"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/ui/ImageKeyboardMentionEditText;-><clinit>()V
```


<a id="b77d1dd0daeab016"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="9afc16b12dba4e9e"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/infra/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="3fba8726f05c3c3b"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/infra/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="309f47e659672d41"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="78431813a7c5779b"></a>

## getDataBinder

DEX: `classes4.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/infra/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="80efb589932e7fe0"></a>

## onActive

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/viewmodel/CachedStateHandle$SavingStateLiveData;->onActive()V
```


<a id="d3e0923b2532e87c"></a>

## $r8$lambda$KqmguNNTF0eUWLAES08IOSlc5GM

DEX: `classes4.dex`. Return: `android.os.Bundle`.

```text
Lcom/linkedin/android/infra/viewmodel/CachedStateHandle;->$r8$lambda$KqmguNNTF0eUWLAES08IOSlc5GM(Lcom/linkedin/android/infra/viewmodel/CachedStateHandle;)Landroid/os/Bundle;
```


<a id="4feef123648119c4"></a>

## onRequestComplete

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/viewpool/ViewPoolHeater$$ExternalSyntheticLambda0;->onRequestComplete(Ljava/util/Map;Lcom/linkedin/android/datamanager/DataManagerException;I)V
```


<a id="191a29db640d8da3"></a>

## intercept

DEX: `classes4.dex`. Return: `com.linkedin.android.webrouter.core.Request`.

```text
Lcom/linkedin/android/infra/webviewer/SalesNavigatorsUrlInterceptor;->intercept(Lcom/linkedin/android/webrouter/core/CurrentActivityGetter;Lcom/linkedin/android/webrouter/core/Request;)Lcom/linkedin/android/webrouter/core/Request;
```

Path/URL literals (presence does not prove endpoint use): `/sales/people/`, `https://play.google.com/store/apps/details?id=com.linkedin.android.salesnavigator`.

<a id="966fe2ebf777eaba"></a>

## launchWebViewer

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/webviewer/WebRouterUtilImpl;->launchWebViewer(Lcom/linkedin/android/sharing/ShareBundleBuilder;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/TrackingData;`, `Lcom/linkedin/android/pegasus/gen/voyager/feed/render/SaveAction;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `http://`, `http://lnkd.in/`.

<a id="b8cfa67cff8b54ba"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/webviewer/WebViewLoadProxy;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `http://lnkd.in/`.

<a id="55e5c43a0f9d092a"></a>

## composeMail

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/webviewer/WebViewerUtils;->composeMail(Landroid/app/Activity;[Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="16e2e7ca0a86b756"></a>

## openInExternalBrowser

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/infra/webviewer/WebViewerUtils;->openInExternalBrowser(Landroid/app/Activity;Ljava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `http://`.
