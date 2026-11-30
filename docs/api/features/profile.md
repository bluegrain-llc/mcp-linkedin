# profile: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invoke](#1802a7d23d88b5ed) | arg0: java.lang.Object | voyagerIdentityDashGameLeaderboard.a704e31b5b3f3a4cc60cf9cd66cb0a6f |
| [onBind](#f85bc6c2356e1c0b) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [invoke](#90ccf22e91c8f8c6) | arg0: java.lang.Object |  |
| [onChanged](#45df74f1244bd1d8) | arg0: java.lang.Object |  |
| [onClick](#274f8b34472480f0) | arg0: android.view.View |  |
| [<init>](#ce1185413edabc62) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.pegasus.gen.common.JsonModel, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.FollowingState, arg6: com.linkedin.android.pem.PemTracker, arg7: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata, arg8: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.FollowingState, arg9: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.FollowingState |  |
| [getDataManagerRequest](#c17f0bd3802a4dff) |  | FEED_FOLLOWING_STATES_DASH |
| [toggleFollow](#371cfb5134970a1c) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.feed.FollowingState, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: com.linkedin.android.pem.PemTracker, arg5: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [<init>](#2726e3b040e45f3d) |  |  |
| [miniProfileRoute](#fed648b06070187f) | arg0: java.lang.String | MINIPROFILE |
| [fetchPrivacySettings](#a16f94a4558f8abf) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String |  |
| [updatePrivacySettings](#2f09d087f1fc9af8) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.PrivacySettings, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.PrivacySettings, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.lang.String |  |
| [invoke](#ff964eb3d1cf333b) | arg0: java.lang.Object |  |
| [<init>](#d7a073096f8dcb16) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: org.json.JSONObject, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Profile, arg6: boolean, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: int |  |
| [getAggregateRequestBuilder](#7e4bcbeefc6bb191) |  | MUX, PROFILE_DASH |
| [parseAggregateResponse](#9ea541a9dbdfb2e5) | arg0: java.util.Map | PROFILE_DASH |
| [<init>](#1fbdfde7bb08ffe6) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: java.lang.String, arg6: com.linkedin.android.tracking.v2.event.PageInstance, arg7: int |  |
| [getDataManagerRequest](#9f7a7b27ee06bdba) |  | PROFILE_DASH |
| [<init>](#433c2bb7dcdec2fa) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#180488b1b40fbddc) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#6b20a92e8127965f) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [<init>](#dc48127a09f9a392) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [getDataManagerRequest](#d550e8cede68bc3c) |  | voyagerIdentityDashProfiles.1324304eaf52875d6ee5aebc56222e84, voyagerIdentityDashProfiles.406b27c2c996219d39fccf0dfd993a46, voyagerIdentityDashProfiles.5ff98f87ee796467330a4a8eb4817cb0, voyagerIdentityDashProfiles.6a51780adf5e394f54d8df01b916dce8, voyagerIdentityDashProfiles.7715603d6fbf049d93f1b65cc93aa11c, voyagerIdentityDashProfiles.e4babfadf5feb61d8723de98e69c24cb |
| [<init>](#2202b139d85b0abb) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.lang.String, arg5: int |  |
| [<init>](#124e2d1df08fb3ce) | arg0: com.linkedin.android.profile.components.ProfileRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String |  |
| [getDataManagerRequest](#f0938a627f6f5ec8) |  | voyagerIdentityDashProfiles.1adcc390339f2f37e7c8904f6f52a164, voyagerIdentityDashProfiles.a057de9ba0b169df44b2aa45200f01a7, voyagerIdentityDashProfiles.f8a674758809c51aadeab288f3be59a0 |
| [<init>](#4c5f409c4333caee) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.infra.shared.MemberUtil, arg2: com.linkedin.android.rumclient.RumSessionProvider, arg3: com.linkedin.consistency.ConsistencyManager, arg4: com.linkedin.android.pem.PemTracker, arg5: com.linkedin.android.profile.graphql.ProfileGraphQLClient, arg6: com.linkedin.android.infra.graphql.GraphQLUtil, arg7: com.linkedin.android.tracking.sensor.MetricsSensor, arg8: com.linkedin.android.infra.lix.LixHelper |  |
| [fetchLocalizedProfileWithEntitiesV2](#59e3ffc7a4495c61) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchProfile](#41d6c3dd29da4918) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchProfile](#a1a45553c88d2917) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.architecture.clearable.ClearableRegistry, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.lang.String, arg5: int |  |
| [fetchProfileByMemberIdentity](#4b6a6803c7d1e580) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String |  |
| [fetchProfileForLocalizedName](#15a1fe3c37082e11) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.architecture.clearable.ClearableRegistry |  |
| [fetchProfileOverflowLiveData](#17aac55af309bb0b) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.architecture.clearable.ClearableRegistry |  |
| [fetchProfileWithFinder](#75f0650beb07875d) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.architecture.clearable.ClearableRegistry, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [fetchProfileWithFinder](#84bbbe865a63dcf6) | arg0: java.lang.String, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.architecture.clearable.ClearableRegistry, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.lang.String |  |
| [<clinit>](#141e3d7a1ccd59bf) |  | PROFILE |
| [<init>](#ff3361c927a59152) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.gen.common.JsonModel, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.smallbusiness.PremiumSmallBusinessProspectSaveState |  |
| [getDataManagerRequest](#704833ae2091b3a3) |  | SAVE_PROSPECT_IN_SMALL_BUSINESS |
| [invokeSuspend](#61479d28c02553e0) | arg0: java.lang.Object |  |
| [<init>](#a709530093a57ec6) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: java.lang.Boolean, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.pegasus.gen.common.Urn |  |
| [getDataManagerRequest](#7df8a8756136be54) |  | PUBLISHING_DASH_SERIES_SUBSCRIBERS |
| [writeToCache](#c189989164ea8b17) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: boolean, arg2: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getProfileActionViewData](#6fd74ffd840375c6) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Profile, arg2: com.linkedin.android.profile.components.actions.ProfileActionConfig, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.actions.ProfileActions, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.actions.ProfileActionType, arg5: com.linkedin.android.pegasus.gen.voyager.deco.jobs.ListedJobApplications, arg6: com.linkedin.android.pegasus.gen.voyager.common.ScreenContext, arg7: java.util.List, arg8: java.lang.String, arg9: boolean, arg10: boolean, arg11: com.linkedin.xmsg.Name |  |
| [disconnect](#c968d7460a722c41) | arg0: com.linkedin.android.profile.components.actions.ProfileActionViewData |  |
| [handleInvitationRelatedActionResponse](#c695ed1f5756d427) | arg0: androidx.lifecycle.MutableLiveData, arg1: com.linkedin.android.architecture.data.Status, arg2: com.linkedin.android.profile.components.actions.ProfileActionViewData |  |
| [handleProfileAction](#63e5e96a3d7f40e0) | arg0: com.linkedin.android.profile.components.actions.ProfileActionViewData |  |
| [optimisticWriteMemberRelationshipForAction](#4a34fdfa2893cd54) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.relationships.MemberRelationship, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.relationships.invitation.InvitationType |  |
| [<init>](#6fd21dd38ceb6b91) | arg0: com.linkedin.android.profile.components.actions.ProfileFeaturedItemRepositoryImpl, arg1: java.util.List, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: int |  |
| [getDataManagerRequest](#1fc8dd79d38f87ac) |  | voyagerIdentityDashProfileFeaturedItemCards.940e5e32b12f38c40d5f5c2fde3e977c, voyagerIdentityDashProfileFeaturedItemCards.cc7895960094e2209338728435675f9c |
| [<init>](#3dfb9e6ac59f682c) | arg0: com.linkedin.android.profile.components.actions.ProfileRecommendationRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: int |  |
| [getDataManagerRequest](#717901b35914c332) |  | voyagerIdentityDashRecommendationRequests.e1e467a8a71abb92e377fc13308556b8, voyagerIdentityDashRecommendations.696e7b4b9a0b8d5cdb380be0b554bb08, voyagerIdentityDashRecommendations.98c68c7c21c1d93cf446f49ae7fc2881, voyagerIdentityDashRecommendations.a201c8709712112bef5082f67e94f9d7 |
| [invoke](#17dca4c5c5478ecb) | arg0: java.lang.Object |  |
| [makeInterstitial$default](#9a5c86d3479f7675) | arg0: com.linkedin.android.profile.components.devsettings.ContentComponents, arg1: int |  |
| [makeCards$default](#d3ea9fcae6c239ec) |  |  |
| [makeVectorImage$default](#c71c83c5e9cf3bd6) | arg0: int, arg1: int, arg2: int |  |
| [<init>](#a0a9cb1570a45f1b) | arg0: com.linkedin.android.profile.components.games.GamesRepositoryImpl, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String, arg5: int |  |
| [getDataManagerRequest](#c0fd2b9050e0c245) |  | voyagerFeedDashGameUpdates.eaee02887eaf2c42d91da3df98924bdd |
| [createGameConnectionReaction](#5d9f6c8ec73f122d) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.game.GameConnectionReactionForCreate, arg1: com.linkedin.android.tracking.v2.event.PageInstance | voyagerIdentityDashGameConnectionReactions.19cc6dc865aa273a8b5c9d6129e59d3d |
| [deleteGameConnectionReactionByType](#4aabcb879faf9891) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.game.GameConnectionReactionType, arg3: com.linkedin.android.tracking.v2.event.PageInstance | voyagerIdentityDashGameConnectionReactions.518e9e5212da5ac3cb04b754c4b2d446 |
| [fetchEndPageByGame](#3f496f5da2c179f6) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance | voyagerIdentityDashGameEndPage.432ed397d560cfe6544e96b17b30747b |
| [fetchGameConnectionFavoriteSuggestions](#3a5fe4d1d66b0b4f) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.Integer, arg3: java.lang.Integer | voyagerIdentityDashGameConnectionFavorites.89e661066184dbe015fb834d1d57a4be |
| [fetchGameConnectionFavorites](#cb669487fc4ac161) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance | voyagerIdentityDashGameConnectionFavorites.bcad87719edfef7d7aedcded36d0a97c |
| [fetchGames](#1488b06e54b28318) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.game.GameEntryPointType, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchLeaderboardByUseCase](#b5096ee2f4994fcf) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.game.GameLeaderboardUseCase | voyagerIdentityDashGameLeaderboard.f0d4e9b7e6789aa618726eef93a7b6ce |
| [fetchLeaderboardFavoritesSnapshot](#d47da1ee4859af76) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance | voyagerIdentityDashGameConnectionsEntities.b0da4734621d9a5ba0dad6a623dfb495 |
| [fetchLeaderboardSnapshotV2](#fcd9a1de1c24593b) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance | voyagerIdentityDashGameConnectionsEntities.91e973299b4fec1da1a38ad858283fc6 |
| [fetchLegoToken](#bb6c3989759b5d68) | arg0: java.lang.String, arg1: com.linkedin.android.health.pem.PemAvailabilityTrackingMetadata |  |
| [fetchOrganizationFollowingState](#4090a54180e1d091) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchPinpointSimilarity](#9e8d3b8c1aec6897) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: java.util.List | voyagerIdentityDashGameEndPage.4bfe88bf4badc74d81bc5a9d2ce3abd3 |
| [updatePlayerGameSettings](#ae4283c1eaaf5e17) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.game.PlayerGameSettingsForUpdate, arg1: com.linkedin.android.tracking.v2.event.PageInstance | voyagerIdentityDashPlayerGameSettings.1cfc60027522b21174a5c11ee7c3651d |
| [invoke](#c153821f8f283d7e) | arg0: java.lang.Object |  |
| [onViewCreated](#1758cbe58f8f5331) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onEvent](#b2def1c38bba05a4) | arg0: java.lang.Object |  |
| [logoUrl](#232773219058abf8) | arg0: java.lang.String, arg1: java.util.Set |  |
| [access$openEventLeaderboard](#1dd2bbbde0e4d584) | arg0: com.linkedin.android.profile.components.games.postgame.GameConnectionsLeaderboardCardPresenter, arg1: com.linkedin.android.identity.profile.games.GameType, arg2: long, arg3: java.lang.String |  |
| [onBind](#ef3b76f8713cdc78) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onBind](#7351afbae810a3b7) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onBind](#331635653a3c9df8) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [invoke](#88ad84f0d7bdfce5) | arg0: java.lang.Object | voyagerIdentityDashGameConnectionFavorites.2cca874ddd0736bc387102e779bf3b09, voyagerMessagingDashMessagingTypeahead.26ee688c09f98485a0761d8d40f7aecf |
| [onViewCreated](#64530eb2dd83a274) | arg0: android.view.View, arg1: android.os.Bundle | voyagerIdentityDashGameConnectionReactions.68cf2959793266d44715499b75f61994, voyagerOrganizationDashOrganizationalPages.217e66e3e8dda79a739db1e2567982b3 |
| [invoke](#ef9326307f4030ab) |  |  |
| [inflateContainer](#7b0949da15e9f306) | arg0: android.view.View, arg1: android.view.LayoutInflater |  |
| [onBind](#f985c9339139e940) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [openPostWithImage](#338712f8e1cf2fd5) | arg0: android.net.Uri, arg1: java.lang.String |  |
| [onBind](#1d96153be540850a) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [invoke](#0a5e805e93d4e538) | arg0: java.lang.Object | voyagerIdentityDashGamePages.1a84fdf8ef62d7b0b7511f376457b00c |
| [onChanged](#c4e5ed4abfc6a6a0) | arg0: java.lang.Object | voyagerIdentityDashGames.577787a32cb826978dc7fd068377bd1c |
| [<init>](#062dfce47d5f7882) | arg0: com.linkedin.android.profile.components.games.postgame.GamesPostExperienceTransformer, arg1: com.linkedin.android.infra.transformations.AsyncTransformations, arg2: com.linkedin.android.profile.components.games.GamesRepository, arg3: com.linkedin.android.infra.lix.LixHelper, arg4: com.linkedin.android.infra.lix.GuestLixHelper, arg5: dagger.Lazy, arg6: com.linkedin.android.litrackinglib.metric.Tracker, arg7: com.linkedin.android.profile.components.FollowingHandler, arg8: android.os.Bundle, arg9: com.linkedin.android.infra.shared.MemberUtil, arg10: com.linkedin.android.home.AppArchCachedLix, arg11: com.linkedin.android.infra.sdui.adaptivetabs.AdaptiveTabProvider, arg12: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg13: com.linkedin.android.feed.framework.update.UpdateTransformer$Factory, arg14: java.lang.String |  |
| [maybeFetchEventLeaderboardMembership](#e4270fc8ec6fc4b2) | arg0: com.linkedin.android.identity.profile.games.GameType, arg1: java.util.List, arg2: int |  |
| [onBind](#1e96d2cf68d1a61d) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [onResponse](#cabb04af0e056ecb) | arg0: com.linkedin.android.datamanager.DataStoreResponse |  |
| [updateAppWidget](#09a1747dc53335bb) | arg0: android.content.Context, arg1: com.linkedin.android.profile.components.games.widgets.GameWidgetFeature, arg2: com.linkedin.android.infra.network.I18NManager, arg3: com.linkedin.android.infra.network.Auth, arg4: com.linkedin.android.litrackinglib.metric.Tracker, arg5: com.linkedin.android.infra.tracking.PageViewEventTracker, arg6: com.linkedin.android.infra.data.FlagshipSharedPreferences, arg7: com.linkedin.android.infra.lix.GuestLixHelper, arg8: com.linkedin.android.infra.lix.LixHelper, arg9: int, arg10: boolean |  |
| [fetchGamesData](#2a423e08e5a73611) | arg0: com.linkedin.android.datamanager.interfaces.RecordTemplateListener | voyagerIdentityDashGames.67a4ea725079f57d34c6452c401c2391 |
| [onCreateView](#044c04f5974c2f2c) | arg0: android.view.LayoutInflater, arg1: android.view.ViewGroup, arg2: android.os.Bundle |  |
| [getRequest](#15be0e41e975a187) | arg0: java.lang.String | voyagerIdentityDashProfiles.6a0ceb478b220bdb91fd0d2366be2226 |
| [<init>](#a773dc2c5232b7f5) | arg0: android.os.Bundle, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: com.linkedin.android.profile.components.topvoice.ProfileTopVoiceRepository, arg4: com.linkedin.android.profile.components.topvoice.ProfileTopVoiceTransformer |  |
| [fireProfileEditError](#073ecb63e909fa08) | arg0: com.linkedin.android.datamanager.DataManagerException |  |
| [<clinit>](#d960b06db3d2fdac) |  |  |
| [getDataBinder](#62227c677c7bca7b) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [onClick](#733fc61548dc71c5) | arg0: android.view.View |  |
| [handleAddRecommendation](#04ac55490b84a344) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.recommendations.Recommendation |  |
| [handleDeleteSkill](#1e5a4a3478a6a293) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Skill |  |
| [handleFeatureOrUnfeature](#f65cddbd0c770848) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.ProfileFeaturedItemCard, arg1: boolean |  |
| [handleIgnoreRecommendationRequest](#333cf2f2c3e202d7) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.recommendations.RecommendationRequest |  |
| [toggleEndorsement](#cc2a0309ea55815a) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.EndorsedSkill |  |
| [toggleSubscribeNewsletter](#76b6dbbdb6d5344d) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.Boolean, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [extractProfileActionControlName](#16ea1580c9b05dd1) | arg0: com.linkedin.android.profile.components.view.ProfileActionComponentAction |  |
| [fetchProfileDetailScreenData](#97de990d3b37f0dc) | arg0: com.linkedin.android.profile.components.view.ProfileDetailScreenArguments, arg1: com.linkedin.android.architecture.clearable.ClearableRegistry, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [handleProfileAction](#bb77ac0e2fa5d85d) | arg0: com.linkedin.android.profile.components.view.ProfileBaseComponentAction, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.tetris.ProfileViewModelResponse, arg2: com.linkedin.android.profile.ProfileViewPemHelper$$ExternalSyntheticLambda0 | LEGO_DASH_WIDGET_ACTION |
| [saveFormElementInput](#db14e47b62923b59) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.common.forms.FormElementInput |  |
| [<init>](#83b02213c9cd263b) | arg0: java.lang.String, arg1: com.linkedin.android.profile.components.view.ProfileContentRepositoryImpl, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager, arg6: int |  |
| [getDataManagerRequest](#02fcb743aace9271) |  | voyagerIdentityDashProfileCards.4077d087e92185ad9e7080515e5f19b1, voyagerIdentityDashProfileCards.bf4680dacf822d868ab0b5f4d43a4aea |
| [<init>](#e10661551bba9660) | arg0: com.linkedin.android.profile.components.view.ProfileContentRepositoryImpl, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#2acb9b6609b66e4f) | arg0: java.lang.String, arg1: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg2: com.linkedin.android.profile.components.view.ProfileContentRepositoryImpl, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#7240a890293abaeb) |  | voyagerIdentityDashProfiles.b29d01a202208fde630a314e340d8abd, voyagerIdentityDashProfiles.c574ac2683ced51761aef1187851f34a |
| [getDeferredCardsInTab](#87d242dfb8dc7e6f) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.lang.String |  |
| [getInitialCardsInTab](#8a5ab2e84da4291d) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: java.lang.String |  |
| [<init>](#879c4edcbc362ee5) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.String, arg5: boolean, arg6: int |  |
| [onSelectedChanged](#b894a2e65851c832) | arg0: androidx.recyclerview.widget.RecyclerView$ViewHolder, arg1: int |  |
| [<clinit>](#6d5b8ebbcf2e9b65) |  |  |
| [getDataBinder](#9f4f0ee29ac3792e) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [_internalCallbackOnClick](#71dda52f8b9eb5bd) | arg0: int, arg1: android.view.View |  |
| [onClick](#bf5e43e8f96f822c) | arg0: android.content.DialogInterface, arg1: int |  |
| [attachViewData](#1330989a7e87b842) | arg0: com.linkedin.android.architecture.viewdata.ViewData |  |
| [onViewCreated](#4813533154fe7571) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<init>](#cb4ec446c8455624) | arg0: com.linkedin.android.profile.contactinfo.ProfileContactInfoRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: int |  |
| [getDataManagerRequest](#4cab2b09dca1056f) |  | voyagerIdentityDashProfiles.8aa5843dfcd1e81a06db3a87fb2e0c20, voyagerOnboardingDashMemberHandles.1b8d06e817a4c9692386860d788d329c |
| [transform](#3344ba21dbe891e2) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.Profile |  |
| [getContentViewModels](#52e35921b095b795) | arg0: com.linkedin.android.profile.contentfirst.ProfileContentCollectionsComponentData$NonEmpty, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentCollectionsContentType, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [getMiniUpdates](#3a11acd156d7df47) | arg0: com.linkedin.android.profile.contentfirst.ProfileContentCollectionsComponentData$NonEmpty, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentCollectionsContentType, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [getTopLevelUpdates](#2c1bbe91954c09a5) | arg0: com.linkedin.android.profile.contentfirst.ProfileContentCollectionsComponentData$NonEmpty, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.creatorprofile.ProfileContentCollectionsContentType, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate |  |
| [getRequestForPage](#1cd0bada9aff94ba) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | voyagerIdentityDashGameConnectionsEntities.7db5bd127942dab6a9baa74bcb324ebd |
| [<init>](#e0c85671855b463f) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [getDataManagerRequest](#25380abb90fa334f) |  | PROFILE_DASH_NEXT_BEST_ACTION |
| [<init>](#d9b0bcd1a87720c6) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.Object, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: int |  |
| [<init>](#9205f29b8a2ee0dc) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: java.lang.Object, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: int |  |
| [<init>](#c213139c644a2d2c) | arg0: com.linkedin.android.datamanager.DataManager, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: java.util.ArrayList, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#0d5bec74fa0d752b) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: org.json.JSONObject, arg4: androidx.collection.ArrayMap |  |
| [<init>](#173fba29a8dd5eb3) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.util.ArrayList, arg2: java.util.HashMap, arg3: org.json.JSONObject |  |
| [<init>](#04758fda66a90779) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg1: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg2: java.util.ArrayList, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager, arg5: int |  |
| [<init>](#dc1b1e0c60cc5a53) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.pages.workemail.WorkEmailRepository, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#0723c24d7796c528) | arg0: com.linkedin.android.premium.analytics.filter.AnalyticsFilterRepositoryImpl, arg1: com.linkedin.android.premium.analytics.filter.PremiumAnalyticsFilterRepository$FetchFiltersArgs, arg2: com.linkedin.android.premium.analytics.filter.PremiumAnalyticsFilterRepository$FetchFiltersArgs, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#a13e712ac6242cc2) | arg0: com.linkedin.android.premium.profilekeyskills.ProfileKeySkillsRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#adc3f0de5b67bf28) | arg0: com.linkedin.android.premium.uam.cancellation.PremiumCancellationRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#44a4599d95442e86) | arg0: com.linkedin.android.premium.uam.mypremium.AtlasMyPremiumRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#85f06e04273c76d2) | arg0: com.linkedin.android.premium.uam.mypremium.GiftingRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#6c9ae3dc4d3771de) | arg0: com.linkedin.android.premium.value.interviewhub.AssessmentsRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#5b5f0ebebed7370d) | arg0: com.linkedin.android.premium.value.interviewhub.LearningContentRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#3fceb2268e244c96) | arg0: com.linkedin.android.premium.value.interviewhub.QuestionResponsesRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: java.util.Set |  |
| [<init>](#62e691f053af4c30) | arg0: com.linkedin.android.profile.components.PrivacySettingsRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#6a2695f4b3e8dc16) | arg0: com.linkedin.android.profile.components.games.GamesRepositoryImpl, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.game.GameEntryPointType, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#ac2c65f883a00c75) | arg0: com.linkedin.android.profile.components.view.ProfileDetailScreenArguments, arg1: com.linkedin.android.profile.components.view.ProfileComponentRepositoryImpl, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String, arg5: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [<init>](#b83d8c36676f5dc9) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.premium.value.business.generatedSuggestion.ProfileGeneratedSuggestionViewRepository, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#3b522d653cc88816) | arg0: java.lang.String, arg1: com.linkedin.android.pages.topcard.PagesMemberTopCardInformationCalloutRepository, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#09d1ea6023ecdbe1) | arg0: java.lang.String, arg1: com.linkedin.android.profile.components.view.ProfileComponentRepositoryImpl, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#0a7eec44bab4a2f1) |  | HIRING_DASH_ORGANIZATION_MEMBER_VERIFICATION, PREMIUM_CANCELLATION_SURVEY, PROFILE_DASH_TREASURY_MEDIA, voyagerIdentityDashGameEntryPoints.2cc82727b49435bd38c227d0a964486a, voyagerIdentityDashProfileCards.7795253f5c2e0f483420f99d3e0ea05c, voyagerIdentityDashProfileCards.b3854b2582c030d57c92d44bad10bdde, voyagerIdentityDashProfileComponents.4d8c0decb1483bab947f7bbaba1c3107, voyagerIdentityDashProfileComponents.5843a2de9f297c898bc3d863a5b7eb69, voyagerIdentityDashProfileComponents.765844901210341877cd57b4f2afe25f, voyagerIdentityDashProfileFeaturedItemCards.c6959120e13dbf3a9ad5f5e198f3310d, voyagerIdentityDashProfileGeneratedSuggestionViews.bb76beef20fb9c9de5b9b61ab7b9930c, voyagerIdentityDashProfilePagedListComponents.5362a513e162156fa1a142cae7e0df71, voyagerIdentityDashProfiles.b783ff0e7780e5ff7608abf920d1b4fd, voyagerOrganizationDashInformationCallout.884693fb43fcc03d9f1ec97a8b121fe6, voyagerPremiumDashAnalyticsFilterClusters.baa484ae3ee3e5aa0ab9e6d8c2537f52, voyagerPremiumDashAssessments.19ddf97e2793aeeab618a7ff422bd3a1, voyagerPremiumDashCustomButtonFormViews.5cd2bf1b442e967fd51b42d541a51630, voyagerPremiumDashCustomUpsellSlotContent.f3310d3407304a49bcbb41db49eb8516, voyagerPremiumDashFeatureAccess.f720cf4fe240cbdf1f614c0c3902ac2a, voyagerPremiumDashInterviewPrepLearningContent.e1d9d61fb2d9b7f0c567907d9a514dd0, voyagerPremiumDashMyPremiumFlow.3fb0e3bc5dac059e088b32f60df9bc4c, voyagerPremiumDashProfileKeySkills.a196661d879ca9c8f94dd0a7b2fcc728, voyagerPremiumDashUpsellSlotContent.b76bd778d2ea92bb66df522f5b232531 |
| [<init>](#5641e0c9469e98a4) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance, arg6: java.lang.String |  |
| [<init>](#9020731d901ee7f5) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#3f601b0ac99515f3) |  | voyagerIdentityDashProfileEditFormPages.36b7b4c4d54b19d1676e46838b13f994, voyagerIdentityDashProfileEditFormPages.80da089effd650ff8f6fb0cb14c18e3e |
| [<init>](#75e883de920c1e02) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: int, arg6: int, arg7: int, arg8: int, arg9: java.lang.String, arg10: long, arg11: java.lang.String, arg12: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#6b435f8da71636f0) |  | voyagerIdentityDashProfileEditFormPages.7ac4581ab2569c989f022e82853830be |
| [<init>](#cdbcee1da396310f) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: long, arg5: java.lang.String, arg6: long, arg7: long, arg8: java.lang.String, arg9: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [getDataManagerRequest](#db2db1a8f383b7ee) |  | voyagerIdentityDashProfileEditFormPages.f29e7f2bbea69ca65e1c051248102949 |
| [<init>](#e8aaf910525df99c) | arg0: com.linkedin.android.premium.uam.redeem.AtlasRedeemRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.RedeemType, arg5: java.lang.String, arg6: java.util.List, arg7: com.linkedin.android.pegasus.dash.gen.voyager.dash.premium.TrackingContextForInput, arg8: java.lang.String, arg9: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#7686a949abe1e36b) | arg0: com.linkedin.android.profile.edit.ProfileAddEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.util.ArrayList, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.gen.avro2pegasus.events.common.identity.ProfileFormEntryPoint, arg5: com.linkedin.android.pegasus.gen.common.Urn, arg6: com.linkedin.android.pegasus.gen.common.Urn, arg7: com.linkedin.android.tracking.v2.event.PageInstance, arg8: java.lang.String |  |
| [getDataManagerRequest](#ebe81cae274a5d6d) |  | voyagerIdentityDashProfileEditFormPages.cbd765d6a9c1aa4bad8ae672a21a6fe2, voyagerPremiumDashPremiumRedeemFlow.611fa371a252840362d44f8f82dd2743 |
| [fetchNextBestActionPage](#f2a9090d10b53bec) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: com.linkedin.android.architecture.clearable.ClearableRegistry, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.ProfileNextBestActionPageType, arg3: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.ProfileEntityUnionForWrite, arg4: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.PreviousPageActionForInput, arg5: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.ProfileNextBestActionPageType |  |
| [fetchProfileEditFormPageLiveData](#232c12ebe90f9293) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn |  |
| [postFormResponses](#3c73a4e9f459886f) | arg0: com.linkedin.android.architecture.clearable.ClearableRegistry, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.gen.avro2pegasus.events.common.identity.ProfileFormEntryPoint |  |
| [onLoadWithArgument](#7dd3020c6a98f517) | arg0: java.lang.Object |  |
| [access$400](#574d327a9ab46200) | arg0: com.linkedin.android.profile.edit.ProfileEditFormPageClickListeners, arg1: com.linkedin.android.profile.edit.ProfileEditFormPageViewData, arg2: com.linkedin.android.profile.edit.ProfileEditFormViewModelInterface, arg3: com.linkedin.android.profile.components.namepronunciation.ProfileNamePronunciationFeature, arg4: com.linkedin.android.profile.edit.view.databinding.ProfileEditFormPageLayoutBinding, arg5: com.linkedin.gen.avro2pegasus.events.common.identity.ProfileFormEntryPoint, arg6: java.lang.String, arg7: boolean, arg8: boolean, arg9: boolean, arg10: com.linkedin.android.profile.edit.ProfileEditFormPageFeature, arg11: com.linkedin.android.profile.edit.ProfileEditFormPageRecommendationFeature, arg12: boolean |  |
| [onChanged](#85aa199d00131aa0) | arg0: java.lang.Object |  |
| [submitFormResponse](#c4ad33774d54bdf2) | arg0: java.util.ArrayList, arg1: com.linkedin.android.profile.edit.treasury.ProfileEditFormPageTreasuryFeature, arg2: com.linkedin.gen.avro2pegasus.events.common.identity.ProfileFormEntryPoint, arg3: boolean, arg4: boolean |  |
| [deleteAndObserveResponse](#f8fbe44e70de002d) | arg0: com.linkedin.android.profile.edit.ProfileEditFormPageFeature, arg1: com.linkedin.android.profile.edit.view.databinding.ProfileEditFormPageLayoutBinding |  |
| [onBind](#904e1a12bf5e20d1) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [showSubmissionErrorMessage](#c1a4e77f5a2133e6) | arg0: android.app.Activity, arg1: com.linkedin.android.infra.shared.BannerUtil, arg2: java.lang.Throwable |  |
| [onViewCreated](#d0d82f24bccba975) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [invoke](#80e55a25be966e3a) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#32de20b9b359b65e) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#ebe6db6e1d647e3b) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#2c162d3b725ed5b8) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#803c288ad3618665) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#3196ff81b7c951b7) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#a771f5153c009777) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#2b6e8b8e56e23ba0) | arg0: java.lang.Object, arg1: java.lang.Object, arg2: java.lang.Object, arg3: java.lang.Object |  |
| [invoke](#bdab93374a574d31) | arg0: java.lang.Object |  |
| [maybeExecuteOneUpdate](#ccd1517116d1ab60) | arg0: com.linkedin.android.profile.edit.builder.ProfileBuilderEntityUpdate, arg1: com.linkedin.android.tracking.v2.event.PageInstance | voyagerIdentityDashPrivacySettings.43046114a61444f7c7201c1d4d59db99, voyagerIdentityDashProfiles.66a32ab40aa50d326db12702b624de71 |
| [<init>](#99f369fce0423ab8) | arg0: java.lang.String, arg1: com.linkedin.android.profile.edit.builder.ProfileBuilderReviewPresenter, arg2: com.linkedin.android.litrackinglib.metric.Tracker, arg3: com.linkedin.android.tracking.v2.event.CustomTrackingEventBuilder[] |  |
| [onClick](#da4f5ba8598c2e41) | arg0: android.view.View |  |
| [fetchNextSection](#033a2dc64aaada24) | arg0: com.linkedin.android.profile.edit.builder.StepState, arg1: com.linkedin.android.profile.edit.builder.ProfileBuilderStepTransitionInput |  |
| [invoke](#4e327d04ee62c713) | arg0: java.lang.Object |  |
| [onChanged](#da8347cb20fc7377) | arg0: java.lang.Object |  |
| [<init>](#6376da97f4c134b3) | arg0: com.linkedin.android.profile.edit.resumetoprofile.ResumeToProfileRepository, arg1: com.linkedin.android.tracking.v2.event.PageInstance, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: java.lang.String, arg4: int |  |
| [getDataManagerRequest](#f29cd860ba006afa) |  | voyagerIdentityDashResumeProfileEntities.46c22c2acde82e16f4d0368646755223, voyagerIdentityDashResumeProfileEntities.46ee9fe8e202850cb2d514f49cb998af, voyagerIdentityDashResumeProfileEntities.77ee1340928a174b908a7280ed30bfb9 |
| [fetchR2pEducationExperienceEntity](#8e2ff26f1574f154) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchR2pPositionExperienceEntity](#ae3db28ecc5faa7f) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [saveR2pResumeProfileDocument](#34961d7ce30a4604) | arg0: com.linkedin.android.tracking.v2.event.PageInstance, arg1: java.lang.String |  |
| [inferR2POnboardingErrorType](#216aa046f7189901) | arg0: com.linkedin.android.architecture.data.Resource |  |
| [<init>](#44298e54cd6596e7) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: android.os.Bundle, arg3: com.linkedin.android.infra.CachedModelStore, arg4: com.linkedin.android.profile.edit.resumetoprofile.ResumeToProfileRepository, arg5: com.linkedin.android.profile.edit.BaseProfileAddEditRepository, arg6: com.linkedin.android.profile.components.PrivacySettingsRepository, arg7: com.linkedin.android.profile.edit.resumetoprofile.edit.ResumeToProfileEditPagerItemTransformer, arg8: com.linkedin.android.profile.edit.resumetoprofile.edit.ResumeToProfileEditFooterTransformer, arg9: com.linkedin.android.profile.edit.resumetoprofile.edit.ResumeToProfileExperienceEntityTransformer, arg10: com.linkedin.android.profile.edit.resumetoprofile.edit.ResumeToProfileEditTransformer, arg11: com.linkedin.android.profile.edit.ProfileEditFormPageTransformer, arg12: com.linkedin.android.forms.FormsSavedState, arg13: com.linkedin.android.litrackinglib.metric.Tracker, arg14: com.linkedin.android.profile.components.ProfileRefreshSignaler, arg15: com.linkedin.android.infra.shared.MemberUtil, arg16: com.linkedin.android.infra.savedstate.SavedState, arg17: com.linkedin.android.infra.lix.LixHelper |  |
| [access$handleResumeAmbryIdUpload](#5a3249c2e37b9d98) | arg0: com.linkedin.android.profile.edit.resumetoprofile.onboarding.ResumeToProfileFeature, arg1: com.linkedin.android.architecture.data.Resource |  |
| [<init>](#cfa43736678e8d08) | arg0: com.linkedin.android.profile.edit.selfid.SelfIdControlsTransformer, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: com.linkedin.android.profile.edit.selfid.SelfIdRepository |  |
| [clickDeleteDialogButton](#b694eb0dc17fc947) | arg0: boolean |  |
| [onClick](#26c229e7bff3795a) | arg0: android.view.View |  |
| [<init>](#311af629aab02d2a) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.Object, arg3: java.lang.Object, arg4: int |  |
| [<init>](#451192a7066d9477) | arg0: com.linkedin.android.architecture.rumtrack.RumContextHolder, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.Object, arg4: com.linkedin.android.tracking.v2.event.PageInstance, arg5: int |  |
| [<init>](#b166e6543f48d858) | arg0: com.linkedin.android.datamanager.DataManager, arg1: java.lang.String, arg2: java.lang.String, arg3: java.util.List, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#e8de3d0e6b9c8ff0) | arg0: com.linkedin.android.profile.edit.builder.ProfileBuilderRepository, arg1: java.util.ArrayList, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#d7970ff1585acebe) | arg0: com.linkedin.android.profile.edit.resumetoprofile.ResumeToProfileRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#b3888479691dd7a6) | arg0: com.linkedin.android.profile.edit.resumetoprofile.ResumeToProfileRepository, arg1: java.util.ArrayList, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#4a7dafd53f7364eb) | arg0: com.linkedin.android.profile.edit.treasury.TreasuryItemRepositoryImpl, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.pegasus.gen.common.Urn, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#83e3c3e8fcb54ec7) | arg0: com.linkedin.android.profile.edit.treasury.TreasuryItemRepositoryImpl, arg1: com.linkedin.android.infra.data.FlagshipDataManager, arg2: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.treasury.TreasuryMediaForUpdateWithId, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#d67bf4134ab77de3) | arg0: com.linkedin.android.profile.recentactivity.ProfileContentFirstRecentActivityRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#51902a6166e5b0c0) | arg0: com.linkedin.android.profile.verification.ProfileVerificationRepository, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.VerifiedInfoUseCase, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#219e82c219a112e5) | arg0: com.linkedin.android.profile.verification.ProfileVerificationRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#c182aa12eb877009) | arg0: com.linkedin.android.publishing.reader.ArticleReaderRepositoryImpl, arg1: kotlin.text.Regex$$ExternalSyntheticLambda1, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#d80b398df1e23dbe) | arg0: com.linkedin.android.search.starter.typeahead.SearchTypeaheadRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: com.linkedin.android.datamanager.resources.DataManagerRequestType, arg4: java.lang.String, arg5: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#96ef501d9da76811) | arg0: com.linkedin.android.sharing.framework.UGCPostRepositoryImpl, arg1: java.util.List, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#76ba0d4f323668ae) | arg0: com.linkedin.android.sharing.pages.schedulepost.SchedulePostDetailRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager, arg4: java.lang.String |  |
| [<init>](#f5541447f4a61abb) | arg0: com.linkedin.android.trust.intervention.InterventionRepository, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#a696b9490923520a) | arg0: com.linkedin.android.trust.intervention.InterventionRepository, arg1: java.lang.String, arg2: com.linkedin.android.tracking.v2.event.PageInstance, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#985a8c77f981178e) | arg0: com.linkedin.android.trust.reporting.ReportingFormPageRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: org.json.JSONObject, arg3: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#1dce9282092b8f88) | arg0: com.linkedin.android.typeahead.pages.TypeaheadPagesCompetitorsEditRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#41a5d0b609bb8f55) | arg0: com.linkedin.android.typeahead.pages.TypeaheadPagesFollowRepository, arg1: com.linkedin.android.datamanager.DataManager, arg2: java.lang.String, arg3: java.lang.String, arg4: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<init>](#690353ac51cd2e6d) | arg0: com.linkedin.android.verification.entrypoint.VerificationEntryPointRepositoryImpl, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.trust.verifications.VerificationEntryPoint, arg2: com.linkedin.android.pegasus.gen.common.Urn, arg3: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [<init>](#b4d6733adac8a539) | arg0: java.lang.String, arg1: com.linkedin.android.pegasus.gen.common.JsonModel, arg2: com.linkedin.android.sharing.pages.shareboxinitialization.ShareboxInitRepository, arg3: com.linkedin.android.tracking.v2.event.PageInstance, arg4: com.linkedin.android.infra.data.FlagshipDataManager |  |
| [getDataManagerRequest](#149f60465716feab) |  | LEARNING_COURSES, TRUST_DASH_CONTENT_REPORTING_FORM, voyagerContentcreationDashShareDetails.95e4ec6a70a887d319e2cef4fca4700a, voyagerContentcreationDashShares.6fc7c2a2cc5151c287f05d5e3a6303a3, voyagerIdentityDashOpenToCards.49e2ab20c0f7885db393d59380a70cdc, voyagerIdentityDashProfileSkills.98d603f347a4cc40d60ae87cdfa465f4, voyagerIdentityDashProfileTreasuryMedia.9cd6e88ecdbcec476e9f8c6554675a65, voyagerIdentityDashProfileTreasuryMedia.c09dd3ecadfc588cb50bb60e9963ba1a, voyagerIdentityDashProfileVerifiedInfo.ab9a7bce24ed75cbff1e76f9e235c35c, voyagerIdentityDashProfiles.1878a04e453e60d21f23979a99a03db3, voyagerIdentityDashProfiles.87ae84a8776ba4cbedcb84ebcf12c810, voyagerIdentityDashResumeProfile.cbc9bb238a54f936846ba6d1d81c8c03, voyagerIdentityDashResumeProfile.f0f9fabde93b57b3084d9de5d62b3136, voyagerIdentityDashSelfIdentification.f49fe322f8d32318ae20cd23fb9884c8, voyagerJobsDashSkillAssessmentCards.79c0b4d827ad35a48459c406d7a0cab1, voyagerOrganizationDashOrganizationalPageFollow.1e3d1091067bdce3672e661b56e40c42, voyagerTrustDashInterventionPage.8fc775d4296d6fdee6237c914ac56bb3, voyagerTrustDashPolicyEducation.933c22ec49003e37a7c5667f18821235, voyagerTrustDashVerificationEntryPointPages.cf2e745bebd5f452a075ced2c7033f32 |
| [fetchProfileViewModelResponseAfterEdit](#2e6902ef53cb2188) | arg0: com.linkedin.android.architecture.data.Resource, arg1: com.linkedin.android.pegasus.gen.common.Urn |  |
| [postTreasury](#51ef46f0ca2f9b6e) | arg0: com.linkedin.android.pegasus.gen.common.Urn |  |
| [postTreasuryCreateDeleteAndReorderSequentially](#31a946ec37c4ade6) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: java.util.List, arg2: java.util.ArrayList, arg3: java.util.List |  |
| [$r8$lambda$b9nMBHzcMVW02JsFXXkEAfEh0e8](#a525ded72c4c1db1) | arg0: com.linkedin.android.profile.edit.treasury.ProfileTreasuryItemEditFeature, arg1: com.linkedin.android.architecture.data.Resource |  |
| [setTreasury](#67eb01af378f1be0) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.contentcreation.ExternalUrlPreview, arg2: java.lang.String, arg3: int, arg4: com.linkedin.android.pegasus.gen.common.Urn, arg5: com.linkedin.android.media.framework.Media |  |
| [updateTreasuryMedia](#8aea162239160e60) | arg0: java.lang.String, arg1: com.linkedin.android.media.framework.Media, arg2: int, arg3: int, arg4: com.linkedin.android.pegasus.gen.common.Urn |  |
| [onChanged](#4ef1de071fbdd53a) | arg0: java.lang.Object |  |
| [deleteTreasuryMedia](#72cd6793c6777b26) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.pegasus.gen.common.Urn, arg2: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [fetchSingleTreasury](#1f2a4017812ed7f0) | arg0: com.linkedin.android.pegasus.gen.common.Urn, arg1: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [<clinit>](#6475f796ed0a049c) |  |  |
| [getDataBinder](#fd3f31f94d4ce18f) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#dd16e6bbf7ff2baa) |  | voyagerDashGeo.3181bcf43a44575f2af7923d60e4db01, voyagerFeedDashGameUpdates.eaee02887eaf2c42d91da3df98924bdd, voyagerFeedDashProfileUpdates.3244128a82854998964389e24bfaa69d, voyagerFeedDashProfileUpdates.5cc799b7ff273219b7fa9e21c08978a1, voyagerIdentityDashGameConnectionFavorites.2cca874ddd0736bc387102e779bf3b09, voyagerIdentityDashGameConnectionFavorites.89e661066184dbe015fb834d1d57a4be, voyagerIdentityDashGameConnectionFavorites.bcad87719edfef7d7aedcded36d0a97c, voyagerIdentityDashGameConnectionReactions.19cc6dc865aa273a8b5c9d6129e59d3d, voyagerIdentityDashGameConnectionReactions.518e9e5212da5ac3cb04b754c4b2d446, voyagerIdentityDashGameConnectionReactions.68cf2959793266d44715499b75f61994, voyagerIdentityDashGameConnectionReactions.a6c5e2d011a3ca688b9b285e0e4c69cb, voyagerIdentityDashGameConnectionReactions.b14f20ba1b5d381788249c33dfd38442, voyagerIdentityDashGameConnectionsEntities.691cde7cb8ecc7267514874596207831, voyagerIdentityDashGameConnectionsEntities.77d13075f0531c11633ac86e4b3e4027, voyagerIdentityDashGameConnectionsEntities.7db5bd127942dab6a9baa74bcb324ebd, voyagerIdentityDashGameConnectionsEntities.91e973299b4fec1da1a38ad858283fc6, voyagerIdentityDashGameConnectionsEntities.b0da4734621d9a5ba0dad6a623dfb495, voyagerIdentityDashGameConnectionsLeaderboard.badf8445c7b5d6589cb0a0e6e3172bda, voyagerIdentityDashGameEndPage.432ed397d560cfe6544e96b17b30747b, voyagerIdentityDashGameEndPage.4bfe88bf4badc74d81bc5a9d2ce3abd3, voyagerIdentityDashGameEntryPoints.2cc82727b49435bd38c227d0a964486a, voyagerIdentityDashGameLeaderboard.a704e31b5b3f3a4cc60cf9cd66cb0a6f, voyagerIdentityDashGameLeaderboard.f0d4e9b7e6789aa618726eef93a7b6ce, voyagerIdentityDashGamePages.1a84fdf8ef62d7b0b7511f376457b00c, voyagerIdentityDashGamePlayers.c475be2958d9169ade111a13dea217f7, voyagerIdentityDashGames.577787a32cb826978dc7fd068377bd1c, voyagerIdentityDashGames.67a4ea725079f57d34c6452c401c2391, voyagerIdentityDashInlineVerification.457eab64fc49e140e3f08096002af503, voyagerIdentityDashInlineVerification.699f5cdaaa81b813e0df83bd1bcde990, voyagerIdentityDashInlineVerification.7e9c482039300305030f889ceaa3f187, voyagerIdentityDashOpenToCards.3c6bebaf8879676cf1470ec4990b20ae, voyagerIdentityDashOpenToCards.49e2ab20c0f7885db393d59380a70cdc, voyagerIdentityDashPhotoFrameBanner.2f0e3ae04fad31b8d32a721080f51799, voyagerIdentityDashPlayerGameSettings.1cfc60027522b21174a5c11ee7c3651d, voyagerIdentityDashPlayerGameSettings.732910e29147793563d810f4e271f8e6, voyagerIdentityDashPrivacySettings.0bb19c6adec82b75da5594c925faf3ee, voyagerIdentityDashPrivacySettings.43046114a61444f7c7201c1d4d59db99, voyagerIdentityDashProductFormSection.581ede8f04d41194e8c6236bdd29c910, voyagerIdentityDashProfileBuilderSections.42ebe08c712be9c65be633393add7ac2, voyagerIdentityDashProfileCards.4077d087e92185ad9e7080515e5f19b1, voyagerIdentityDashProfileCards.7795253f5c2e0f483420f99d3e0ea05c, voyagerIdentityDashProfileCards.7c9a7a64b7a338415bf6d05ea8f358e7, voyagerIdentityDashProfileCards.97261cde2902cd975ba91ae52bfc3127, voyagerIdentityDashProfileCards.b3854b2582c030d57c92d44bad10bdde, voyagerIdentityDashProfileCards.bf4680dacf822d868ab0b5f4d43a4aea, voyagerIdentityDashProfileComponents.4d8c0decb1483bab947f7bbaba1c3107, voyagerIdentityDashProfileComponents.5843a2de9f297c898bc3d863a5b7eb69, voyagerIdentityDashProfileComponents.765844901210341877cd57b4f2afe25f, voyagerIdentityDashProfileComponents.9463e430f904dd114fe856c8f23008ff, voyagerIdentityDashProfileEditFormPages.174c17540c01e2b44a2d622dd77baa46, voyagerIdentityDashProfileEditFormPages.36b7b4c4d54b19d1676e46838b13f994, voyagerIdentityDashProfileEditFormPages.7ac4581ab2569c989f022e82853830be, voyagerIdentityDashProfileEditFormPages.80da089effd650ff8f6fb0cb14c18e3e, voyagerIdentityDashProfileEditFormPages.c10b00ac26661749070fcc9988e5ed70, voyagerIdentityDashProfileEditFormPages.cbd765d6a9c1aa4bad8ae672a21a6fe2, voyagerIdentityDashProfileEditFormPages.f29e7f2bbea69ca65e1c051248102949, voyagerIdentityDashProfileEditFormPages.f80676fda0cbd0988531d04407946767, voyagerIdentityDashProfileEditFormPages.fb01e592800953eaa728cb21241a8323, voyagerIdentityDashProfileEducations.2f53e74bf4628adfaa651188bba767ea, voyagerIdentityDashProfileFeaturedItemCards.940e5e32b12f38c40d5f5c2fde3e977c, voyagerIdentityDashProfileFeaturedItemCards.c6959120e13dbf3a9ad5f5e198f3310d, voyagerIdentityDashProfileFeaturedItemCards.cc7895960094e2209338728435675f9c, voyagerIdentityDashProfileGoals.1c62ac608c59fecc62def9b204cfcb2b, voyagerIdentityDashProfileNextBestActionPages.07909117e8f9ffb5b13ddb9926ca3b4d, voyagerIdentityDashProfilePagedListComponents.5362a513e162156fa1a142cae7e0df71, voyagerIdentityDashProfilePhotoFrames.8d27e9e31d101e3c14cc60fc5e618cfe, voyagerIdentityDashProfilePositions.9ccec26be2b2c99f3bcf197cab095b76, voyagerIdentityDashProfileSkills.98d603f347a4cc40d60ae87cdfa465f4, voyagerIdentityDashProfileTopVoiceBadgeDetails.aafcc61c17c4dcf3efbb903ea000a426, voyagerIdentityDashProfileTreasuryMedia.07f52a35fb0793b9f64f997e0ff8e033, voyagerIdentityDashProfileTreasuryMedia.11a23f65e03121322cadde86d9b84eed, voyagerIdentityDashProfileTreasuryMedia.48a6d4755eaa8dd6407a650f31ae332a, voyagerIdentityDashProfileTreasuryMedia.9cd6e88ecdbcec476e9f8c6554675a65, voyagerIdentityDashProfileTreasuryMedia.c09dd3ecadfc588cb50bb60e9963ba1a, voyagerIdentityDashProfileTreasuryMedia.d73d89a5009dfee0c3ed8a2d2a7d42a4, voyagerIdentityDashProfileTreasuryMedia.f1aa7e24f18d82ca20241a522059cd43, voyagerIdentityDashProfileTypeaheadFormSuggestionViewModels.7980424ff29d00d2aee8767860705888, voyagerIdentityDashProfileVerifiedInfo.ab9a7bce24ed75cbff1e76f9e235c35c, voyagerIdentityDashProfileViewModelResponses.0f5617224b0230fd1a504119c4ef666f, voyagerIdentityDashProfiles.1adcc390339f2f37e7c8904f6f52a164, voyagerIdentityDashProfiles.5efd433e7b85341ef8c04249ce581ae1, voyagerIdentityDashProfiles.6a51780adf5e394f54d8df01b916dce8, voyagerIdentityDashProfiles.b0bf8b2acbad301f910d208c9b87c505, voyagerIdentityDashProfiles.f35bfc1b003ef672ba4015c0c74e2e72, voyagerIdentityDashRecommendationRequests.e1e467a8a71abb92e377fc13308556b8, voyagerIdentityDashRecommendations.696e7b4b9a0b8d5cdb380be0b554bb08, voyagerIdentityDashRecommendations.98c68c7c21c1d93cf446f49ae7fc2881, voyagerIdentityDashRecommendations.a201c8709712112bef5082f67e94f9d7, voyagerIdentityDashResumeProfile.cbc9bb238a54f936846ba6d1d81c8c03, voyagerIdentityDashResumeProfile.f0f9fabde93b57b3084d9de5d62b3136, voyagerIdentityDashResumeProfileEntities.46c22c2acde82e16f4d0368646755223, voyagerIdentityDashResumeProfileEntities.46ee9fe8e202850cb2d514f49cb998af, voyagerIdentityDashResumeProfileEntities.77ee1340928a174b908a7280ed30bfb9, voyagerIdentityDashSelfIdentification.f49fe322f8d32318ae20cd23fb9884c8, voyagerIdentityDashSelfIdentification.fc7795a63b1293e6bbc1a096b1a3bd5a, voyagerIdentityDashSelfIdentificationControls.b2983f439b83c8fbaee074e18f99f202, voyagerJobsDashResumes.69e90c56cf38f11bccd9f60917e63874, voyagerMessagingDashMessagingTypeahead.26ee688c09f98485a0761d8d40f7aecf, voyagerNewsDashStorylines.685a6a4399c94330004baae62dfdf893, voyagerOrganizationDashCompanies.dc95107ad4653bd0c926b7731a8e2507, voyagerOrganizationDashOrganizationalPages.217e66e3e8dda79a739db1e2567982b3 |
| [<init>](#5b93b11d362af970) |  |  |
| [createProfileTreasuryMedia](#e2b498e74bcf478b) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.treasury.TreasuryMediaForCreate, arg1: java.lang.String | voyagerIdentityDashProfileTreasuryMedia.d73d89a5009dfee0c3ed8a2d2a7d42a4 |
| [fullProfileWithEntitiesV2](#9402aa3fff252f5c) | arg0: java.lang.String | voyagerIdentityDashProfiles.069e83ac4609b7ab20a7240204e1ce8c |
| [gameEventOrganizationFollowingState](#5ef99e4e664dc146) | arg0: java.lang.String | voyagerOrganizationDashCompanies.dc95107ad4653bd0c926b7731a8e2507 |
| [gamesFindConnectionsPlayedByGame](#cda48f6f289faed4) | arg0: java.lang.Integer, arg1: java.lang.Integer, arg2: java.lang.String | voyagerIdentityDashGamePlayers.c475be2958d9169ade111a13dea217f7 |
| [localizedProfileWithEntitiesV2](#205f8f1a81dfe48a) | arg0: java.lang.String | voyagerIdentityDashProfiles.59d6ae638aa2ca72096dd4e4f325ef30 |
| [profileNextBestActionPages](#8cf6242423c715e8) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.ProfileNextBestActionPageType, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.PreviousPageActionForInput, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String, arg6: java.lang.String, arg7: java.lang.String, arg8: java.lang.String, arg9: java.lang.String, arg10: java.lang.String, arg11: java.lang.String, arg12: java.lang.String, arg13: java.lang.String, arg14: java.lang.String, arg15: java.lang.String, arg16: com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.forms.ProfileNextBestActionPageType | voyagerIdentityDashProfileNextBestActionPages.07909117e8f9ffb5b13ddb9926ca3b4d |
| [profilePrivacySettings](#dfee2758ad6eaa21) |  | voyagerIdentityDashPrivacySettings.0bb19c6adec82b75da5594c925faf3ee |
| [profileTreasuryMediaByEducation](#ed3f8716b890840a) | arg0: java.lang.Integer, arg1: java.lang.Integer, arg2: java.lang.String | voyagerIdentityDashProfileTreasuryMedia.07f52a35fb0793b9f64f997e0ff8e033 |
| [profileTreasuryMediaByPosition](#2ee9214f30623cee) | arg0: java.lang.Integer, arg1: java.lang.Integer, arg2: java.lang.String | voyagerIdentityDashProfileTreasuryMedia.48a6d4755eaa8dd6407a650f31ae332a |
| [profileTreasuryMediaByProfileEntity](#20621544137b284c) | arg0: java.lang.Integer, arg1: java.lang.Integer, arg2: java.lang.String | voyagerIdentityDashProfileTreasuryMedia.11a23f65e03121322cadde86d9b84eed |
| [onClick](#c1a77274501bdf71) | arg0: android.view.View |  |
| [onFragmentResult](#b0fa3a9a5267a8d0) | arg0: java.lang.String, arg1: android.os.Bundle |  |
| [invoke](#b9ebb57f1fe813dd) | arg0: java.lang.Object |  |
| [<init>](#8e9683e940e6a4cf) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: java.lang.String, arg2: com.linkedin.android.infra.shared.MemberUtil, arg3: com.linkedin.android.profile.components.ProfileRepository, arg4: com.linkedin.android.infra.savedstate.SavedState |  |
| [<init>](#f09ec7494c13f441) | arg0: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg1: com.linkedin.android.profile.components.ProfileRepository, arg2: com.linkedin.android.profile.photo.frameedit.ProfilePhotoFrameRepository, arg3: com.linkedin.android.profile.photo.frameedit.ProfilePhotoFrameEditFragmentViewDataTransformer, arg4: com.linkedin.android.infra.shared.MemberUtil, arg5: com.linkedin.android.profile.components.ProfileRefreshSignaler, arg6: java.lang.String |  |
| [removeExistingFrameAndStatus](#de776f1e68baf4f9) |  |  |
| [onClick](#9864a5b93888a98e) | arg0: android.content.DialogInterface, arg1: int |  |
| [<clinit>](#5790524eb7c51dfc) |  | PROFILE_DASH_PHOTO_FRAMES |
| [getAggregateRequestBuilder](#998761d4f5c47c99) |  | MUX, PROFILE_DASH |
| [parseAggregateResponse](#518380f958cc1b4c) | arg0: java.util.Map | PROFILE_DASH |
| [invoke](#7a83a7eb50df60a9) | arg0: java.lang.Object |  |
| [invoke$com$linkedin$android$profile$toplevel$topcard$ProfileTopCardFeature$$ExternalSyntheticLambda1](#8f3c327144acdaa2) | arg0: java.lang.Object |  |
| [invoke](#1b74260c709aa35e) | arg0: java.lang.Object |  |
| [handlePostActionIfNeeded](#bd9b21f1bf47ab42) | arg0: com.linkedin.android.architecture.feature.FeatureViewModel, arg1: com.linkedin.android.profile.toplevel.ProfileTopLevelPromoTriggerAction |  |
| [invoke](#c0805786f18c6b2b) | arg0: java.lang.Object |  |
| [onDialogItemClick](#222c983b562744a9) | arg0: int |  |
| [handleBlockNavigationResponse](#3b9cfde28a841689) | arg0: com.linkedin.android.infra.feature.NavigationResponse |  |
| [fetchInvitationComposeViewData](#7009643ea091c27e) | arg0: java.lang.String |  |
| [onViewCreated](#50d399b2ff1d9954) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [onClick](#0c553691db9dadcc) | arg0: android.view.View | NOTIFICATION_EDGE_SETTING |
| [onEvent](#41c4d33eb1c54c83) | arg0: java.lang.Object |  |
| [downloadDocument](#1b2faf89d8af888e) |  | MEDIA_ASSET_STATUS_V2 |
| [onBind](#e53665938c598f08) | arg0: com.linkedin.android.architecture.viewdata.ViewData, arg1: androidx.databinding.ViewDataBinding |  |
| [invoke](#d24ab203bb3eeeab) | arg0: java.lang.Object |  |
| [onViewCreated](#1b8f244d8a5b503d) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [getC2paUrlSpan](#eddcf22ac21ea893) |  |  |
| [<init>](#9e1ee9a2476e5acb) | arg0: android.os.Bundle, arg1: com.linkedin.android.infra.tracking.PageInstanceRegistry, arg2: java.lang.String, arg3: com.linkedin.android.profile.verification.ProfileVerifiedInfoTransformer, arg4: com.linkedin.android.profile.verification.ProfileVerificationRepository |  |
| [<clinit>](#587d6ac883c34d72) |  |  |
| [getDataBinder](#680f69629d7f23af) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [getDataBinder](#daae7014d7d60186) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View[], arg2: int |  |
| [internalGetViewDataBinding0$17](#e5009323cf2ea126) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int, arg3: java.lang.Object |  |
| [executeBindings](#e559e3d915cc0e3f) |  |  |

<a id="1802a7d23d88b5ed"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/ProfileViewPemHelper$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `organizationUrn` | `toString(register:v5)` | Unknown |
| `gameTypeId` | `register:v1` | Unknown |
| `useCase` | `register:v3` | Unknown |

Persisted queries: `voyagerIdentityDashGameLeaderboard.a704e31b5b3f3a4cc60cf9cd66cb0a6f`.
Response fields: `identityDashGameLeaderboardByOrganization`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/Game;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameEndPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameLeaderboard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GamePlayState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameStoredRecord;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/PersonalStats;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/Player;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/PlayerDetailsUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccess;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumCardUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumExploreView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumFeatureCategoryTab;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumFlowDataUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/plans/PremiumChooserFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/smallbusiness/PremiumSmallBusinessProspectSaveState;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/Me;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/profile/ProfileSduiBridgeImpl$RefreshRequest;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;`, `Lcom/linkedin/android/profile/components/games/postgame/GamesLeaderboardDetailFeature$LeaderboardInput;`, `Lcom/linkedin/android/profile/components/view/detail/ProfileDetailScreenFragmentViewData;`, `Lproto/sdui/actions/core/PresentationStyle;`. See the model inventory for field types.

<a id="f85bc6c2356e1c0b"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/backgroundimage/upload/ProfileBackgroundImageUploadHeaderPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.lummi.ai`.

<a id="90ccf22e91c8f8c6"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/backgroundimage/upload/ProfileSaveBackgroundImageFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/profile/photo/edit/ProfileUpdateArgumentData;`. See the model inventory for field types.

<a id="45df74f1244bd1d8"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/completionhub/PCHubFeature$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/selfid/SelfIdentificationControlInsight;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/StandardizedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/Question;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/InterviewPrepLearningContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/InterviewPrepLearningContentType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/InterviewPrepLearningContentVideo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TargetUrnUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoFragment;`, `Lcom/linkedin/android/profile/edit/selfid/SelfIdControlInsightBottomSheetFragment;`. See the model inventory for field types.

<a id="274f8b34472480f0"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/completionhub/PCHubFragment$2;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/ask/li-default-new`.

<a id="ce1185413edabc62"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/FollowingHandler$Companion$toggleFollow$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;)V
```


<a id="c17f0bd3802a4dff"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/FollowingHandler$Companion$toggleFollow$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `FEED_FOLLOWING_STATES_DASH`.
Model declarations: `Lcom/linkedin/android/profile/components/FollowingHandler$Companion$toggleFollow$1;`. See the model inventory for field types.

<a id="371cfb5134970a1c"></a>

## toggleFollow

DEX: `classes3.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/FollowingHandler$Companion;->toggleFollow(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingType;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="2726e3b040e45f3d"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/GraphQLActionTransformations;-><init>()V
```


<a id="fed648b06070187f"></a>

## miniProfileRoute

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/profile/components/MiniProfileRoutes;->miniProfileRoute(Ljava/lang/String;)Ljava/lang/String;
```

Central routes: `MINIPROFILE`.

<a id="a16f94a4558f8abf"></a>

## fetchPrivacySettings

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/PrivacySettingsRepositoryImpl;->fetchPrivacySettings(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="2f09d087f1fc9af8"></a>

## updatePrivacySettings

DEX: `classes6.dex`. Return: `androidx.lifecycle.MediatorLiveData`.

```text
Lcom/linkedin/android/profile/components/PrivacySettingsRepositoryImpl;->updatePrivacySettings(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PrivacySettings;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PrivacySettings;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/MediatorLiveData;
```


<a id="ff964eb3d1cf333b"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/components/ProfileFeatureImpl$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponse$Builder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponse;`. See the model inventory for field types.

<a id="d7a073096f8dcb16"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$10;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;ZLcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="7e4bcbeefc6bb191"></a>

## getAggregateRequestBuilder

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$10;->getAggregateRequestBuilder()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```

Central routes: `MUX`, `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$10;`. See the model inventory for field types.

<a id="9ea541a9dbdfb2e5"></a>

## parseAggregateResponse

DEX: `classes6.dex`. Return: `com.linkedin.android.infra.AggregateResponse`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$10;->parseAggregateResponse(Ljava/util/Map;)Lcom/linkedin/android/infra/AggregateResponse;
```

Central routes: `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$10;`. See the model inventory for field types.

<a id="1fbdfde7bb08ffe6"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$2;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="9f7a7b27ee06bdba"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$2;`. See the model inventory for field types.

<a id="433c2bb7dcdec2fa"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$3;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="180488b1b40fbddc"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$3;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="6b20a92e8127965f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$3;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="dc48127a09f9a392"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$3;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="d550e8cede68bc3c"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `guide-entry-points` | `toString(ProfileWithGuide)` | Unknown |
| `guide-entry-points` | `toString(ProfileWithGuide)` | Unknown |
| `guide-entry-points` | `toString(ProfileWithGuide)` | Unknown |

Persisted queries: `voyagerIdentityDashProfiles.1324304eaf52875d6ee5aebc56222e84`, `voyagerIdentityDashProfiles.406b27c2c996219d39fccf0dfd993a46`, `voyagerIdentityDashProfiles.5ff98f87ee796467330a4a8eb4817cb0`, `voyagerIdentityDashProfiles.6a51780adf5e394f54d8df01b916dce8`, `voyagerIdentityDashProfiles.7715603d6fbf049d93f1b65cc93aa11c`, `voyagerIdentityDashProfiles.e4babfadf5feb61d8723de98e69c24cb`.
Response fields: `failed-entry-points-response`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$3;`. See the model inventory for field types.

<a id="2202b139d85b0abb"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$7;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;I)V
```


<a id="124e2d1df08fb3ce"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$7;-><init>(Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;)V
```


<a id="f0938a627f6f5ec8"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl$7;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerIdentityDashProfiles.1adcc390339f2f37e7c8904f6f52a164`, `voyagerIdentityDashProfiles.a057de9ba0b169df44b2aa45200f01a7`, `voyagerIdentityDashProfiles.f8a674758809c51aadeab288f3be59a0`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="4c5f409c4333caee"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/rumclient/RumSessionProvider;Lcom/linkedin/consistency/ConsistencyManager;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;Lcom/linkedin/android/infra/graphql/GraphQLUtil;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/infra/lix/LixHelper;)V
```


<a id="59e3ffc7a4495c61"></a>

## fetchLocalizedProfileWithEntitiesV2

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;->fetchLocalizedProfileWithEntitiesV2(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="41d6c3dd29da4918"></a>

## fetchProfile

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;->fetchProfile(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="a1a45553c88d2917"></a>

## fetchProfile

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;->fetchProfile(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;I)Landroidx/lifecycle/LiveData;
```


<a id="4b6a6803c7d1e580"></a>

## fetchProfileByMemberIdentity

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;->fetchProfileByMemberIdentity(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="15a1fe3c37082e11"></a>

## fetchProfileForLocalizedName

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;->fetchProfileForLocalizedName(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```


<a id="17aac55af309bb0b"></a>

## fetchProfileOverflowLiveData

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;->fetchProfileOverflowLiveData(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;)Landroidx/lifecycle/LiveData;
```


<a id="75f0650beb07875d"></a>

## fetchProfileWithFinder

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;->fetchProfileWithFinder(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Landroidx/lifecycle/LiveData;
```


<a id="84bbbe865a63dcf6"></a>

## fetchProfileWithFinder

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/ProfileRepositoryImpl;->fetchProfileWithFinder(Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="141e3d7a1ccd59bf"></a>

## <clinit>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileRoutes;-><clinit>()V
```

Central routes: `PROFILE`.

<a id="ff3361c927a59152"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/ProfileTopCardSaveProspectActionRepository$Companion$performSaveProspectDataManagerRequest$resource$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/smallbusiness/PremiumSmallBusinessProspectSaveState;)V
```


<a id="704833ae2091b3a3"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/ProfileTopCardSaveProspectActionRepository$Companion$performSaveProspectDataManagerRequest$resource$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `SAVE_PROSPECT_IN_SMALL_BUSINESS`.
Model declarations: `Lcom/linkedin/android/profile/components/ProfileTopCardSaveProspectActionRepository$Companion$performSaveProspectDataManagerRequest$resource$1;`. See the model inventory for field types.

<a id="61479d28c02553e0"></a>

## invokeSuspend

DEX: `classes5.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/components/ProfileTopCardSaveProspectActionRepository$Companion$toggleSaveState$1;->invokeSuspend(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/smallbusiness/PremiumSmallBusinessProspectSaveState$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/smallbusiness/PremiumSmallBusinessProspectSaveState;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/profile/components/ProfileTopCardSaveProspectActionRepository$Companion$toggleSaveState$1;`. See the model inventory for field types.

<a id="a709530093a57ec6"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/SubscribeNewsletterHandler$Companion$toggleSubscribe$1;-><init>(Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/Boolean;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```


<a id="7df8a8756136be54"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/SubscribeNewsletterHandler$Companion$toggleSubscribe$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PUBLISHING_DASH_SERIES_SUBSCRIBERS`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/profile/components/SubscribeNewsletterHandler$Companion$toggleSubscribe$1;`. See the model inventory for field types.

<a id="c189989164ea8b17"></a>

## writeToCache

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/SubscribeNewsletterHandler$Companion;->writeToCache(Lcom/linkedin/android/pegasus/gen/common/Urn;ZLcom/linkedin/android/infra/data/FlagshipDataManager;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/SubscribeAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/SubscribeAction;`. See the model inventory for field types.

<a id="6fd74ffd840375c6"></a>

## getProfileActionViewData

DEX: `classes6.dex`. Return: `com.linkedin.android.profile.components.actions.ProfileActionViewData`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileActionUtilImpl;->getProfileActionViewData(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;Lcom/linkedin/android/profile/components/actions/ProfileActionConfig;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActions;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;Lcom/linkedin/android/pegasus/gen/voyager/deco/jobs/ListedJobApplications;Lcom/linkedin/android/pegasus/gen/voyager/common/ScreenContext;Ljava/util/List;Ljava/lang/String;ZZLcom/linkedin/xmsg/Name;)Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/VerifyAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/smallbusiness/PremiumSmallBusinessProspectSaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/Connection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationshipUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/NoConnection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/NoInvitation;`. See the model inventory for field types.

<a id="c968d7460a722c41"></a>

## disconnect

DEX: `classes6.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileActionsFeatureDashImpl;->disconnect(Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;)Landroidx/lifecycle/MutableLiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;`. See the model inventory for field types.

<a id="c695ed1f5756d427"></a>

## handleInvitationRelatedActionResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileActionsFeatureDashImpl;->handleInvitationRelatedActionResponse(Landroidx/lifecycle/MutableLiveData;Lcom/linkedin/android/architecture/data/Status;Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;`. See the model inventory for field types.

<a id="63e5e96a3d7f40e0"></a>

## handleProfileAction

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileActionsFeatureDashImpl;->handleProfileAction(Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/semaphore/SemaphoreContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/FollowingState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActions;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/RecommendationInitiationContext$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeNavigationContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeOptionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/smallbusiness/PremiumSmallBusinessProspectSaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationType;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/ScreenContext;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/sales-messaging-compose`.

<a id="4a34fdfa2893cd54"></a>

## optimisticWriteMemberRelationshipForAction

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileActionsRepositoryDash;->optimisticWriteMemberRelationshipForAction(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationType;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationshipUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationshipUnionForWrite$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/NoConnection$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/Invitation$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationUnionForWrite$Builder;`. See the model inventory for field types.

<a id="6fd21dd38ceb6b91"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileFeaturedItemRepositoryImpl$add$1;-><init>(Lcom/linkedin/android/profile/components/actions/ProfileFeaturedItemRepositoryImpl;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="1fc8dd79d38f87ac"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileFeaturedItemRepositoryImpl$add$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `urnsToRemove` | `register:v0` | Unknown |
| `urnsToFeature` | `register:v0` | Unknown |

Persisted queries: `voyagerIdentityDashProfileFeaturedItemCards.940e5e32b12f38c40d5f5c2fde3e977c`, `voyagerIdentityDashProfileFeaturedItemCards.cc7895960094e2209338728435675f9c`.
Response fields: `doFeatureItemsIdentityDashProfileFeaturedItemCards`, `doUnfeatureItemsIdentityDashProfileFeaturedItemCards`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="3dfb9e6ac59f682c"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileRecommendationRepository$delete$1;-><init>(Lcom/linkedin/android/profile/components/actions/ProfileRecommendationRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="717901b35914c332"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/actions/ProfileRecommendationRepository$delete$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `recommendationRequestUrn` | `toString(register:v4)` | Unknown |
| `doDismissIdentityDashRecommendations` | `toString(m(field:Lcom/linkedin/android/profile/components/actions/ProfileRecommendationRepository;->profileGraphQLClient Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;,voyagerIdentityDashRecommendations.a201c8709712112bef5082f67e94f9d7,ProfileRecommendationsDismiss))` | Unknown |
| `doAddToProfileIdentityDashRecommendations` | `toString(m(field:Lcom/linkedin/android/profile/components/actions/ProfileRecommendationRepository;->profileGraphQLClient Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;,voyagerIdentityDashRecommendations.98c68c7c21c1d93cf446f49ae7fc2881,ProfileRecommendationsAddToProfile))` | Unknown |

Persisted queries: `voyagerIdentityDashRecommendationRequests.e1e467a8a71abb92e377fc13308556b8`, `voyagerIdentityDashRecommendations.696e7b4b9a0b8d5cdb380be0b554bb08`, `voyagerIdentityDashRecommendations.98c68c7c21c1d93cf446f49ae7fc2881`, `voyagerIdentityDashRecommendations.a201c8709712112bef5082f67e94f9d7`.
Response fields: `doAddToProfileIdentityDashRecommendations`, `doDeleteIdentityDashRecommendations`, `doDismissIdentityDashRecommendations`, `doIgnoreIdentityDashRecommendationRequests`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponse;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/profile/components/actions/ProfileRecommendationRepository$delete$1;`. See the model inventory for field types.

<a id="17dca4c5c5478ecb"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/components/detail/ProfileDetailScreenViewModel$$ExternalSyntheticLambda2;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="9a5c86d3479f7675"></a>

## makeInterstitial$default

DEX: `classes6.dex`. Return: `com.linkedin.android.pegasus.dash.gen.voyager.dash.identity.profile.tetris.ProfileInterstitialComponent`.

```text
Lcom/linkedin/android/profile/components/devsettings/ContentComponents;->makeInterstitial$default(Lcom/linkedin/android/profile/components/devsettings/ContentComponents;I)Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileInterstitialComponent;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/SystemImageName;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialNavigationClickThroughAction$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/component/interstitial/InterstitialViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileInterstitialComponent$Builder;`, `Lcom/linkedin/android/profile/components/devsettings/ProfileComponentsDevSettingsViewModelKt;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/in/me`.

<a id="d3ea9fcae6c239ec"></a>

## makeCards$default

DEX: `classes6.dex`. Return: `java.util.ArrayList`.

```text
Lcom/linkedin/android/profile/components/devsettings/ProfileComponentsDevSettingsViewModelKt;->makeCards$default()Ljava/util/ArrayList;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/SystemImageName;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttribute$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttributeData$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/CompletionMeterComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ComponentUnion$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/EntityComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/FixedListComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/InsightComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ListDecorationType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/PathStyle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/PremiumUpsellComponent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/TextComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellCard$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellLayoutStyle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent$Builder;`, `Lcom/linkedin/android/profile/components/devsettings/EntityComponentWithImageVariants;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/in/me`, `https://www.linkedin.com/premium/products/?upsellOrderOrigin=test`.

<a id="c71c83c5e9cf3bd6"></a>

## makeVectorImage$default

DEX: `classes6.dex`. Return: `com.linkedin.android.pegasus.merged.gen.common.VectorImage`.

```text
Lcom/linkedin/android/profile/components/devsettings/ProfileComponentsDevSettingsViewModelKt;->makeVectorImage$default(III)Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/common/VectorArtifact$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage$Builder;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://content.linkedin.com/content/dam/me/brand/en-us/brand-home/logos/In-Blue-Logo.png.original.png`.

<a id="a0a9cb1570a45f1b"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl$fetchGameFeedDashUpdatesByGameUrn$1;-><init>(Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="c0fd2b9050e0c245"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl$fetchGameFeedDashUpdatesByGameUrn$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(gameEventOrganizationFollowingState(field:Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->profileGraphQLClient Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;,toString(register:v2)))` | Unknown |

Persisted queries: `voyagerFeedDashGameUpdates.eaee02887eaf2c42d91da3df98924bdd`.
Response fields: `feedDashGameUpdatesByGameUpdateByGameUrn`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/InfiniteScrollMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl$fetchGameFeedDashUpdatesByGameUrn$1;`. See the model inventory for field types.

<a id="5d9f6c8ec73f122d"></a>

## createGameConnectionReaction

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->createGameConnectionReaction(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionReactionForCreate;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionReactions.19cc6dc865aa273a8b5c9d6129e59d3d`.
Response fields: `createIdentityDashGameConnectionReactions`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="4aabcb879faf9891"></a>

## deleteGameConnectionReactionByType

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->deleteGameConnectionReactionByType(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionReactionType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(parameter:arg0)` | Unknown |
| `profileUrn` | `toString(parameter:arg1)` | Unknown |
| `reactionType` | `parameter:arg2` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionReactions.518e9e5212da5ac3cb04b754c4b2d446`.
Response fields: `doDeleteReactionByTypeIdentityDashGameConnectionReactions`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="3f496f5da2c179f6"></a>

## fetchEndPageByGame

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchEndPageByGame(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(parameter:arg0)` | Unknown |

Persisted queries: `voyagerIdentityDashGameEndPage.432ed397d560cfe6544e96b17b30747b`.
Response fields: `identityDashGameEndPageByGame`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameEndPage;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="3a5fe4d1d66b0b4f"></a>

## fetchGameConnectionFavoriteSuggestions

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchGameConnectionFavoriteSuggestions(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/Integer;Ljava/lang/Integer;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `toString(parameter:arg0)` | Unknown |
| `start` | `register:v7` | Unknown |
| `count` | `register:v8` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionFavorites.89e661066184dbe015fb834d1d57a4be`.
Response fields: `identityDashGameConnectionFavoritesByFindFavoritesSuggestions`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsFavorite;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="cb669487fc4ac161"></a>

## fetchGameConnectionFavorites

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchGameConnectionFavorites(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `toString(parameter:arg0)` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionFavorites.bcad87719edfef7d7aedcded36d0a97c`.
Response fields: `identityDashGameConnectionFavoritesByFavorites`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsFavorite;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsFavoritesMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="1488b06e54b28318"></a>

## fetchGames

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchGames(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameEntryPointType;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="b5096ee2f4994fcf"></a>

## fetchLeaderboardByUseCase

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchLeaderboardByUseCase(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameLeaderboardUseCase;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(register:v6)` | Unknown |
| `useCase` | `register:v7` | Unknown |

Persisted queries: `voyagerIdentityDashGameLeaderboard.f0d4e9b7e6789aa618726eef93a7b6ce`.
Response fields: `identityDashGameLeaderboardByUseCase`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameLeaderboard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameLeaderboardUseCase;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="d47da1ee4859af76"></a>

## fetchLeaderboardFavoritesSnapshot

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchLeaderboardFavoritesSnapshot(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(parameter:arg0)` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionsEntities.b0da4734621d9a5ba0dad6a623dfb495`.
Response fields: `identityDashGameConnectionsEntitiesByLeaderboardFavoritesSnapshot`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsLeaderboardMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="fcd9a1de1c24593b"></a>

## fetchLeaderboardSnapshotV2

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchLeaderboardSnapshotV2(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(parameter:arg0)` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionsEntities.91e973299b4fec1da1a38ad858283fc6`.
Response fields: `identityDashGameConnectionsEntitiesByLeaderboardSnapshotV2`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsLeaderboardMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="bb6c3989759b5d68"></a>

## fetchLegoToken

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchLegoToken(Ljava/lang/String;Lcom/linkedin/android/health/pem/PemAvailabilityTrackingMetadata;)Landroidx/lifecycle/LiveData;
```


<a id="4090a54180e1d091"></a>

## fetchOrganizationFollowingState

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchOrganizationFollowingState(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="9e8d3b8c1aec6897"></a>

## fetchPinpointSimilarity

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->fetchPinpointSimilarity(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/util/List;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `answer` | `parameter:arg1` | Unknown |
| `guesses` | `parameter:arg2` | Unknown |

Persisted queries: `voyagerIdentityDashGameEndPage.4bfe88bf4badc74d81bc5a9d2ce3abd3`.
Response fields: `doCalculateSimilarityIdentityDashGameEndPage`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/PinpointSimilarity;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="ae4283c1eaaf5e17"></a>

## updatePlayerGameSettings

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;->updatePlayerGameSettings(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/PlayerGameSettingsForUpdate;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerIdentityDashPlayerGameSettings.1cfc60027522b21174a5c11ee7c3651d`.
Response fields: `updateIdentityDashPlayerGameSettings`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="c153821f8f283d7e"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/components/games/experience/GamesFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameLeaderboard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameLeaderboardUseCase;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/ProfileOccupationUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Position;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/profile/components/games/experience/GamesConnectionsArgumentInput;`. See the model inventory for field types.

<a id="1758cbe58f8f5331"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/experience/GamesVisibilityBottomSheetFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6290167`.

<a id="b2def1c38bba05a4"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/profile/components/games/experience/GamesWebViewFragmentV2$webViewEventObserver$1;->onEvent(Ljava/lang/Object;)Z
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="232773219058abf8"></a>

## logoUrl

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/profile/components/games/postgame/EventLeaderboardConfig$Companion;->logoUrl(Ljava/lang/String;Ljava/util/Set;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/`.

<a id="1dd2bbbde0e4d584"></a>

## access$openEventLeaderboard

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardCardPresenter;->access$openEventLeaderboard(Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardCardPresenter;Lcom/linkedin/android/identity/profile/games/GameType;JLjava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/games/%s/results/leaderboard/event?leaderboardUrn=%s`.

<a id="ef3b76f8713cdc78"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardCardPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6290167`.

<a id="7351afbae810a3b7"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardDetailFragmentPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAANhWV2u0gxGfQVqvFdyXumKW3g.gif`.

<a id="331635653a3c9df8"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardEntityPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Model declarations: `Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardEntityViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAANHYeWEtteo9RXiDnqhXBI5bBw.gif`, `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAASfPo-OQ_t9FRKmrKsVtn5gKOA.gif`.

<a id="88ad84f0d7bdfce5"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardFavoritesEditorFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `register:v0` | Unknown |
| `favoriteConnectionProfileUrns` | `register:v4` | Unknown |
| `keyword` | `register:v12` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionFavorites.2cca874ddd0736bc387102e779bf3b09`, `voyagerMessagingDashMessagingTypeahead.26ee688c09f98485a0761d8d40f7aecf`.
Response fields: `doUpdateFavoritesIdentityDashGameConnectionFavorites`, `messagingDashMessagingTypeaheadByTypeaheadKeyword`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsFavorite;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingTypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/RecipientEntity;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/RecipientEntityViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata;`, `Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardFavoritesEditorFeature;`. See the model inventory for field types.

<a id="64530eb2dd83a274"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardReactionDetailBottomSheetFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(register:v2)` | Unknown |
| `targetMemberUrn` | `toString(register:v3)` | Unknown |
| `reactionType` | `toGraphQL(next(register:v1))` | Unknown |
| `count` | `valueOf(100)` | Unknown |
| `start` | `valueOf(register:v4)` | Unknown |
| `universalName` | `field:Lcom/linkedin/android/profile/components/games/postgame/GameMascotConfig;->universalName Ljava/lang/String;` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionReactions.68cf2959793266d44715499b75f61994`, `voyagerOrganizationDashOrganizationalPages.217e66e3e8dda79a739db1e2567982b3`.
Response fields: `identityDashGameConnectionReactionsByByTargetMemberAndType`, `organizationDashOrganizationalPagesByPageTypeAndIdOrVanityName`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionReaction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPage;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/profile/components/games/postgame/GameConnectionsLeaderboardReactionDetailBottomSheetFragment;`. See the model inventory for field types.

<a id="ef9326307f4030ab"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GameShareUtils$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="7b0949da15e9f306"></a>

## inflateContainer

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesBottomSheetShareFragment;->inflateContainer(Landroid/view/View;Landroid/view/LayoutInflater;)V
```


<a id="f985c9339139e940"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesChicletItemPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media//AAYABATzAAwAAQAAAAAAAHePe7QwZusQRB-So6KT019a8g.gif`, `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAGl8i-s_ynkFTgGn1CQQzjbkgA.gif`, `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAIiqcm0UhkirSEG44MDTvZHEBA.gif`, `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAJNYRYHqBdACRfiyxelZ-UhpWQ.gif`, `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAJzBBNzCXAjkRJWCnChluao5yA.gif`, `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAKQkO-hxFgPCRc2GCQwUFbYFYA.gif`.

<a id="338712f8e1cf2fd5"></a>

## openPostWithImage

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesPostComposer;->openPostWithImage(Landroid/net/Uri;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Origin;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/games`.

<a id="1d96153be540850a"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesPostExperienceShareScreenPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/games/`.

<a id="0a5e805e93d4e538"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesPostGameExperienceImpl$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameTypeId` | `register:v9` | Unknown |
| `useCase` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameUseCase;->CONNECTION_INVITES_BONUS Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameUseCase;` | Unknown |

Persisted queries: `voyagerIdentityDashGamePages.1a84fdf8ef62d7b0b7511f376457b00c`.
Response fields: `identityDashGamePagesByGameTypeAndUseCase`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GamePage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameUseCase;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c4e5ed4abfc6a6a0"></a>

## onChanged

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesPostGameExperienceImpl$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `build(register:v2)` | Unknown |

Persisted queries: `voyagerIdentityDashGames.577787a32cb826978dc7fd068377bd1c`.
Response fields: `updateIdentityDashGames`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/Game;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameEntryPoint;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameForUpdateWithId$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GamePlayState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GamePuzzle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameStateForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameStoredRecordForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/TrailSegmentForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="062dfce47d5f7882"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesPostGameExperienceImpl;-><init>(Lcom/linkedin/android/profile/components/games/postgame/GamesPostExperienceTransformer;Lcom/linkedin/android/infra/transformations/AsyncTransformations;Lcom/linkedin/android/profile/components/games/GamesRepository;Lcom/linkedin/android/infra/lix/LixHelper;Lcom/linkedin/android/infra/lix/GuestLixHelper;Ldagger/Lazy;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/profile/components/FollowingHandler;Landroid/os/Bundle;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/home/AppArchCachedLix;Lcom/linkedin/android/infra/sdui/adaptivetabs/AdaptiveTabProvider;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/feed/framework/update/UpdateTransformer$Factory;Ljava/lang/String;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameEntryPointType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/NetworkVisibilitySetting;`. See the model inventory for field types.

<a id="e4270fc8ec6fc4b2"></a>

## maybeFetchEventLeaderboardMembership

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesPostGameExperienceImpl;->maybeFetchEventLeaderboardMembership(Lcom/linkedin/android/identity/profile/games/GameType;Ljava/util/List;I)V
```

Model declarations: `Lcom/linkedin/android/profile/components/games/postgame/GamesPostGameExperienceImpl;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAYsKpcOPeootSaGMkBzYpm8zpQ.png`.

<a id="1e96d2cf68d1a61d"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/postgame/GamesStreakCardPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAEGRQ_m6ZqMDRsyiSiUWxCjNgQ.gif`, `https://media.licdn.com/media/AAYABATzAAwAAQAAAAAAAZifJSZwtvzWTFmRKKjCxP1RbQ.gif`.

<a id="cabb04af0e056ecb"></a>

## onResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/widget/GamesWidget$$ExternalSyntheticLambda1;->onResponse(Lcom/linkedin/android/datamanager/DataStoreResponse;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="09a1747dc53335bb"></a>

## updateAppWidget

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/widget/GamesWidget;->updateAppWidget(Landroid/content/Context;Lcom/linkedin/android/profile/components/games/widgets/GameWidgetFeature;Lcom/linkedin/android/infra/network/I18NManager;Lcom/linkedin/android/infra/network/Auth;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/infra/tracking/PageViewEventTracker;Lcom/linkedin/android/infra/data/FlagshipSharedPreferences;Lcom/linkedin/android/infra/lix/GuestLixHelper;Lcom/linkedin/android/infra/lix/LixHelper;IZ)V
```


<a id="2a423e08e5a73611"></a>

## fetchGamesData

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/games/widgets/GameWidgetFeatureImpl;->fetchGamesData(Lcom/linkedin/android/datamanager/interfaces/RecordTemplateListener;)V
```

Persisted queries: `voyagerIdentityDashGames.67a4ea725079f57d34c6452c401c2391`.
Response fields: `identityDashGamesAll`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/Game;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="044c04f5974c2f2c"></a>

## onCreateView

DEX: `classes6.dex`. Return: `android.view.View`.

```text
Lcom/linkedin/android/profile/components/lms/SponsorshipPermissionsWebviewFragment;->onCreateView(Landroid/view/LayoutInflater;Landroid/view/ViewGroup;Landroid/os/Bundle;)Landroid/view/View;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/sponsorship-permissions`.

<a id="15be0e41e975a187"></a>

## getRequest

DEX: `classes4.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/components/sdui/ProfileModelRefreshQueryProvider;->getRequest(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerIdentityDashProfiles.6a0ceb478b220bdb91fd0d2366be2226`.
Response fields: `identityDashProfilesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`. See the model inventory for field types.

<a id="a773dc2c5232b7f5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/topvoice/ProfileTopVoiceFeature;-><init>(Landroid/os/Bundle;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/profile/components/topvoice/ProfileTopVoiceRepository;Lcom/linkedin/android/profile/components/topvoice/ProfileTopVoiceTransformer;)V
```


<a id="073ecb63e909fa08"></a>

## fireProfileEditError

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/tracking/ProfileErrorTrackingRepo;->fireProfileEditError(Lcom/linkedin/android/datamanager/DataManagerException;)V
```


<a id="d960b06db3d2fdac"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="62227c677c7bca7b"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/profile/components/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="733fc61548dc71c5"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/InlineVerificationComponentPresenter$$ExternalSyntheticLambda1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerificationInputType;`, `Lcom/linkedin/android/profile/components/view/InlineVerificationComponentPresenter;`, `Lcom/linkedin/android/profile/components/view/InlineVerificationComponentViewData;`. See the model inventory for field types.

<a id="04ac55490b84a344"></a>

## handleAddRecommendation

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileActionComponentHandler;->handleAddRecommendation(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/recommendations/Recommendation;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/recommendations/Recommendation;`. See the model inventory for field types.

<a id="1e5a4a3478a6a293"></a>

## handleDeleteSkill

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileActionComponentHandler;->handleDeleteSkill(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Skill;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Skill;`. See the model inventory for field types.

<a id="f65cddbd0c770848"></a>

## handleFeatureOrUnfeature

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileActionComponentHandler;->handleFeatureOrUnfeature(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileFeaturedItemCard;Z)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileFeaturedItemCard;`. See the model inventory for field types.

<a id="333cf2f2c3e202d7"></a>

## handleIgnoreRecommendationRequest

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileActionComponentHandler;->handleIgnoreRecommendationRequest(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/recommendations/RecommendationRequest;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/recommendations/RecommendationRequest;`. See the model inventory for field types.

<a id="cc2a0309ea55815a"></a>

## toggleEndorsement

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileActionComponentRepositoryImpl;->toggleEndorsement(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/EndorsedSkill;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/EndorsedSkill;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="76b6dbbdb6d5344d"></a>

## toggleSubscribeNewsletter

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileActionComponentRepositoryImpl;->toggleSubscribeNewsletter(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/Boolean;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="16ea1580c9b05dd1"></a>

## extractProfileActionControlName

DEX: `classes6.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/profile/components/view/ProfileActionComponentTransformer;->extractProfileActionControlName(Lcom/linkedin/android/profile/components/view/ProfileActionComponentAction;)Ljava/lang/String;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/premium/PremiumGAIComposeOptionAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/EndorsedSkill;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/CollapseExpandAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ComposeOptionAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/DeleteSkillAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/DeleteTreasuryAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/DismissAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/EndorsedSkillAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/FeatureOrUnfeatureAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/FollowingStateAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/IgnoreRecommendationRequestAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/NavigationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/OverflowAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/PremiumUpsellModalAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/RecommendationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/SeeMoreOrLessAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/UnfeatureAction;`, `Lcom/linkedin/android/profile/components/view/AddRecommendationV2;`, `Lcom/linkedin/android/profile/components/view/CollapseExpand;`, `Lcom/linkedin/android/profile/components/view/ComposeOption;`, `Lcom/linkedin/android/profile/components/view/DeleteSkillV2;`, `Lcom/linkedin/android/profile/components/view/DeleteTreasuryV2;`, `Lcom/linkedin/android/profile/components/view/Dismiss;`, `Lcom/linkedin/android/profile/components/view/EndorsementV2;`, `Lcom/linkedin/android/profile/components/view/FeatureOrUnfeatureV2;`, `Lcom/linkedin/android/profile/components/view/FollowingV2;`, `Lcom/linkedin/android/profile/components/view/GroupMembership;`, `Lcom/linkedin/android/profile/components/view/IgnoreRecommendationRequestV2;`, `Lcom/linkedin/android/profile/components/view/Navigation;`, `Lcom/linkedin/android/profile/components/view/Overflow;`, `Lcom/linkedin/android/profile/components/view/PremiumGAIComposeOption;`, `Lcom/linkedin/android/profile/components/view/PremiumUpsellModal;`, `Lcom/linkedin/android/profile/components/view/SeeMoreOrLess;`, `Lcom/linkedin/android/profile/components/view/UnfeatureV2;`. See the model inventory for field types.

<a id="97de990d3b37f0dc"></a>

## fetchProfileDetailScreenData

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileComponentRepositoryImpl;->fetchProfileDetailScreenData(Lcom/linkedin/android/profile/components/view/ProfileDetailScreenArguments;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="bb77ac0e2fa5d85d"></a>

## handleProfileAction

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileComponentsFeature;->handleProfileAction(Lcom/linkedin/android/profile/components/view/ProfileBaseComponentAction;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponse;Lcom/linkedin/android/profile/ProfileViewPemHelper$$ExternalSyntheticLambda0;)Landroidx/lifecycle/LiveData;
```

Central routes: `LEGO_DASH_WIDGET_ACTION`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/premium/PremiumGAIComposeOptionAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/tracking/PageKey;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Certification;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Education;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Position;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileFeaturedItemCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Project;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/recommendations/Recommendation;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/CollapseExpandAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ComposeOptionAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/DeleteSkillAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/DeleteTreasuryAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/DetailScreenNavigationDestination;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/DismissAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/EndorsedSkillAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/FeatureOrUnfeatureAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/FollowingStateAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/IgnoreRecommendationRequestAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ModalAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/NavigationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/NavigationDestinationUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/OverflowAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/PremiumUpsellModalAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/RecommendationAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/SeeMoreOrLessAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/TreasurySectionUrnUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/UnfeatureAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeNavigationContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/compose/ComposeOption;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/LegoWidgetActionEvent$Builder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/ScreenContext;`, `Lcom/linkedin/android/profile/components/view/AddRecommendation;`, `Lcom/linkedin/android/profile/components/view/AddRecommendationV2;`, `Lcom/linkedin/android/profile/components/view/CollapseExpand;`, `Lcom/linkedin/android/profile/components/view/ComposeOption;`, `Lcom/linkedin/android/profile/components/view/ConnectOrAccept;`, `Lcom/linkedin/android/profile/components/view/DeleteSkill;`, `Lcom/linkedin/android/profile/components/view/DeleteSkillV2;`, `Lcom/linkedin/android/profile/components/view/DeleteTreasury;`, `Lcom/linkedin/android/profile/components/view/DeleteTreasuryV2;`, `Lcom/linkedin/android/profile/components/view/Dismiss;`, `Lcom/linkedin/android/profile/components/view/Endorsement;`, `Lcom/linkedin/android/profile/components/view/EndorsementV2;`, `Lcom/linkedin/android/profile/components/view/FeatureOrUnfeature;`, `Lcom/linkedin/android/profile/components/view/FeatureOrUnfeatureV2;`, `Lcom/linkedin/android/profile/components/view/Following;`, `Lcom/linkedin/android/profile/components/view/FollowingV2;`, `Lcom/linkedin/android/profile/components/view/GroupMembership;`, `Lcom/linkedin/android/profile/components/view/IgnoreRecommendationRequest;`, `Lcom/linkedin/android/profile/components/view/IgnoreRecommendationRequestV2;`, `Lcom/linkedin/android/profile/components/view/Navigation;`, `Lcom/linkedin/android/profile/components/view/Overflow;`, `Lcom/linkedin/android/profile/components/view/PremiumGAIComposeOption;`, `Lcom/linkedin/android/profile/components/view/PremiumUpsellModal;`, `Lcom/linkedin/android/profile/components/view/ProfileModalAction;`, `Lcom/linkedin/android/profile/components/view/ProfileOverflowMenuItemComponentAction$DeleteRecommendationGiven;`, `Lcom/linkedin/android/profile/components/view/ProfileOverflowMenuItemComponentAction$DismissRecommendation;`, `Lcom/linkedin/android/profile/components/view/SaveOrUnsave;`, `Lcom/linkedin/android/profile/components/view/SeeMoreOrLess;`, `Lcom/linkedin/android/profile/components/view/SubscribeNewsletter;`, `Lcom/linkedin/android/profile/components/view/Unfeature;`, `Lcom/linkedin/android/profile/components/view/UnfeatureV2;`. See the model inventory for field types.

<a id="db14e47b62923b59"></a>

## saveFormElementInput

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileComponentsFeature;->saveFormElementInput(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;)Landroidx/lifecycle/LiveData;
```


<a id="83b02213c9cd263b"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl$getInitialCardsInTab$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="02fcb743aace9271"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl$getInitialCardsInTab$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerIdentityDashProfileCards.4077d087e92185ad9e7080515e5f19b1`, `voyagerIdentityDashProfileCards.bf4680dacf822d868ab0b5f4d43a4aea`.
Response fields: `identityDashProfileCardsByDeferredCards`, `identityDashProfileCardsByInitialCards`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Card;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl$getInitialCardsInTab$1;`. See the model inventory for field types.

<a id="e10661551bba9660"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl$getPrimaryLocalizedContent$1;-><init>(Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="2acb9b6609b66e4f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl$getPrimaryLocalizedContent$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="7240a890293abaeb"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl$getPrimaryLocalizedContent$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerIdentityDashProfiles.b29d01a202208fde630a314e340d8abd`, `voyagerIdentityDashProfiles.c574ac2683ced51761aef1187851f34a`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl$getPrimaryLocalizedContent$1;`. See the model inventory for field types.

<a id="87d242dfb8dc7e6f"></a>

## getDeferredCardsInTab

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl;->getDeferredCardsInTab(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="8a5ab2e84da4291d"></a>

## getInitialCardsInTab

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/components/view/ProfileContentRepositoryImpl;->getInitialCardsInTab(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="879c4edcbc362ee5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/ProfileDetailScreenArguments;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;ZI)V
```


<a id="b894a2e65851c832"></a>

## onSelectedChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/ReorderablePagedListItemCallback;->onSelectedChanged(Landroidx/recyclerview/widget/RecyclerView$ViewHolder;I)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Component;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ComponentUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ContentComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/EntityComponent;`, `Lcom/linkedin/android/profile/components/view/ReorderablePagedListItemCallback;`. See the model inventory for field types.

<a id="6d5b8ebbcf2e9b65"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="9f4f0ee29ac3792e"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/profile/components/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="71dda52f8b9eb5bd"></a>

## _internalCallbackOnClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/components/view/databinding/FragmentSponsorshipPermissionsWebviewBindingImpl;->_internalCallbackOnClick(ILandroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/sponsorship-permissions`.

<a id="bf5e43e8f96f822c"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoActionSheetDialog;->onClick(Landroid/content/DialogInterface;I)V
```

Path/URL literals (presence does not prove endpoint use): `http://`, `https://`, `https://www.twitter.com/`.

<a id="1330989a7e87b842"></a>

## attachViewData

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoEntryItemPresenter;->attachViewData(Lcom/linkedin/android/architecture/viewdata/ViewData;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a762822?hcppcid=search`.

<a id="4813533154fe7571"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoFragment;`. See the model inventory for field types.

<a id="cb4ec446c8455624"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoRepository$1;-><init>(Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;I)V
```


<a id="4cab2b09dca1056f"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `viewee` | `toString(register:v1)` | Unknown |
| `profileUrn` | `toString(field:Lcom/linkedin/restli/common/EmptyRecord;->BUILDER Lcom/linkedin/restli/common/EmptyRecordBuilder;)` | Unknown |

Persisted queries: `voyagerIdentityDashProfiles.8aa5843dfcd1e81a06db3a87fb2e0c20`, `voyagerOnboardingDashMemberHandles.1b8d06e817a4c9692386860d788d329c`.
Response fields: `identityDashProfilesById`, `onboardingDashMemberHandlesByVieweeWithLocationRestriction`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/onboarding/handles/MemberHandle;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoRepository$1;`. See the model inventory for field types.

<a id="3344ba21dbe891e2"></a>

## transform

DEX: `classes6.dex`. Return: `com.linkedin.android.profile.contactinfo.ProfileContactInfoViewData`.

```text
Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoTransformer;->transform(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;)Lcom/linkedin/android/profile/contactinfo/ProfileContactInfoViewData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/handles/EmailAddress;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/handles/PhoneNumber;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InstantMessenger;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InstantMessengerProvider;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PrivacySettings;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/TwitterHandle;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/WeChatContactInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Website;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/Connection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationship;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationshipData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/MemberRelationshipUnion;`, `Lcom/linkedin/android/pegasus/merged/gen/common/Date$Builder;`, `Lcom/linkedin/android/pegasus/merged/gen/common/Date;`, `Lcom/linkedin/android/pegasus/merged/gen/common/PhoneNumber;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/in/`.

<a id="52e35921b095b795"></a>

## getContentViewModels

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/contentfirst/ContentFirstProfileFeature;->getContentViewModels(Lcom/linkedin/android/profile/contentfirst/ProfileContentCollectionsComponentData$NonEmpty;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/profile/contentfirst/ProfileContentCollectionsComponentData$NonEmpty;`. See the model inventory for field types.

<a id="3a11acd156d7df47"></a>

## getMiniUpdates

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/contentfirst/ContentFirstProfileFeature;->getMiniUpdates(Lcom/linkedin/android/profile/contentfirst/ProfileContentCollectionsComponentData$NonEmpty;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/profile/contentfirst/ProfileContentCollectionsComponentData$NonEmpty;`. See the model inventory for field types.

<a id="2c1bbe91954c09a5"></a>

## getTopLevelUpdates

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/contentfirst/ContentFirstProfileFeature;->getTopLevelUpdates(Lcom/linkedin/android/profile/contentfirst/ProfileContentCollectionsComponentData$NonEmpty;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/creatorprofile/ProfileContentCollectionsContentType;Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/profile/contentfirst/ProfileContentCollectionsComponentData$NonEmpty;`. See the model inventory for field types.

<a id="1cd0bada9aff94ba"></a>

## getRequestForPage

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `toString(register:v3)` | Unknown |
| `delta` | `valueOf(register:v2)` | Unknown |
| `count` | `valueOf(register:v8)` | Unknown |
| `start` | `valueOf(register:v7)` | Unknown |

Persisted queries: `voyagerIdentityDashGameConnectionsEntities.7db5bd127942dab6a9baa74bcb324ebd`.
Response fields: `identityDashGameConnectionsEntitiesByFavoritesLeaderboard`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameConnectionsEntity;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$$ExternalSyntheticLambda0;`. See the model inventory for field types.

<a id="e0c85671855b463f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$10;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="25380abb90fa334f"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$10;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `PROFILE_DASH_NEXT_BEST_ACTION`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`. See the model inventory for field types.

<a id="d9b0bcd1a87720c6"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="9205f29b8a2ee0dc"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="c213139c644a2d2c"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="0d5bec74fa0d752b"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lorg/json/JSONObject;Landroidx/collection/ArrayMap;)V
```


<a id="173fba29a8dd5eb3"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/util/ArrayList;Ljava/util/HashMap;Lorg/json/JSONObject;)V
```


<a id="04758fda66a90779"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="dc1b1e0c60cc5a53"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/pages/workemail/WorkEmailRepository;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="0723c24d7796c528"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/premium/analytics/filter/AnalyticsFilterRepositoryImpl;Lcom/linkedin/android/premium/analytics/filter/PremiumAnalyticsFilterRepository$FetchFiltersArgs;Lcom/linkedin/android/premium/analytics/filter/PremiumAnalyticsFilterRepository$FetchFiltersArgs;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="a13e712ac6242cc2"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/premium/profilekeyskills/ProfileKeySkillsRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="adc3f0de5b67bf28"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/premium/uam/cancellation/PremiumCancellationRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="44a4599d95442e86"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/premium/uam/mypremium/AtlasMyPremiumRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="85f06e04273c76d2"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/premium/uam/mypremium/GiftingRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="6c9ae3dc4d3771de"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/premium/value/interviewhub/AssessmentsRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="5b5f0ebebed7370d"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/premium/value/interviewhub/LearningContentRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="3fceb2268e244c96"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/premium/value/interviewhub/QuestionResponsesRepository;Lcom/linkedin/android/datamanager/DataManager;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/util/Set;)V
```


<a id="62e691f053af4c30"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/profile/components/PrivacySettingsRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="6a2695f4b3e8dc16"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/profile/components/games/GamesRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameEntryPointType;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="ac2c65f883a00c75"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/profile/components/view/ProfileDetailScreenArguments;Lcom/linkedin/android/profile/components/view/ProfileComponentRepositoryImpl;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)V
```


<a id="b83d8c36676f5dc9"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/premium/value/business/generatedSuggestion/ProfileGeneratedSuggestionViewRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="3b522d653cc88816"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Ljava/lang/String;Lcom/linkedin/android/pages/topcard/PagesMemberTopCardInformationCalloutRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="09d1ea6023ecdbe1"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;-><init>(Ljava/lang/String;Lcom/linkedin/android/profile/components/view/ProfileComponentRepositoryImpl;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="0a7eec44bab4a2f1"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$14;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `reorderedEntities` | `register:v1` | Unknown |
| `profilePagedListComponentUrns` | `register:v14` | Unknown |
| `sectionType` | `register:v3` | Unknown |
| `parentItemUrn` | `register:v4` | Unknown |
| `subSectionType` | `register:v5` | Unknown |
| `tabIndex` | `register:v6` | Unknown |
| `profileCardUrns` | `register:v14` | Unknown |
| `gameEntryPointType` | `register:v14` | Unknown |
| `urnsToFeature` | `register:v1` | Unknown |
| `interviewPrepLearningContentUrn` | `register:v9` | Unknown |
| `slug` | `register:v9` | Unknown |
| `viewer` | `toString(register:v9)` | Unknown |
| `doSubmitFormPremiumDashCustomButtonFormViews` | `urn:li:fsd_premiumUpsellSlot:COMPANY_DECISION_MAKERS_UPSELL_CARD` | Unknown |
| `featureAccessType` | `register:v14` | Unknown |
| `jobTitleUrn` | `register:v14` | Unknown |
| `analyticsEntityUrn` | `build(new:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnionForInput$Builder;)` | Unknown |
| `surfaceType` | `of(SIMILAR_PAGE_FOLLOWERS)` | Unknown |
| `query` | `register:v3` | Unknown |
| `organizationalPage` | `toString(register:v9)` | Unknown |
| `informationCalloutContext` | `field:Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/callout/InformationCalloutContext;->TOP_CARD_MEMBER_VIEW Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/callout/InformationCalloutContext;` | Unknown |

Central routes: `HIRING_DASH_ORGANIZATION_MEMBER_VERIFICATION`, `PREMIUM_CANCELLATION_SURVEY`, `PROFILE_DASH_TREASURY_MEDIA`.
Persisted queries: `voyagerIdentityDashGameEntryPoints.2cc82727b49435bd38c227d0a964486a`, `voyagerIdentityDashProfileCards.7795253f5c2e0f483420f99d3e0ea05c`, `voyagerIdentityDashProfileCards.b3854b2582c030d57c92d44bad10bdde`, `voyagerIdentityDashProfileComponents.4d8c0decb1483bab947f7bbaba1c3107`, `voyagerIdentityDashProfileComponents.5843a2de9f297c898bc3d863a5b7eb69`, `voyagerIdentityDashProfileComponents.765844901210341877cd57b4f2afe25f`, `voyagerIdentityDashProfileFeaturedItemCards.c6959120e13dbf3a9ad5f5e198f3310d`, `voyagerIdentityDashProfileGeneratedSuggestionViews.bb76beef20fb9c9de5b9b61ab7b9930c`, `voyagerIdentityDashProfilePagedListComponents.5362a513e162156fa1a142cae7e0df71`, `voyagerIdentityDashProfiles.b783ff0e7780e5ff7608abf920d1b4fd`, `voyagerOrganizationDashInformationCallout.884693fb43fcc03d9f1ec97a8b121fe6`, `voyagerPremiumDashAnalyticsFilterClusters.baa484ae3ee3e5aa0ab9e6d8c2537f52`, `voyagerPremiumDashAssessments.19ddf97e2793aeeab618a7ff422bd3a1`, `voyagerPremiumDashCustomButtonFormViews.5cd2bf1b442e967fd51b42d541a51630`, `voyagerPremiumDashCustomUpsellSlotContent.f3310d3407304a49bcbb41db49eb8516`, `voyagerPremiumDashFeatureAccess.f720cf4fe240cbdf1f614c0c3902ac2a`, `voyagerPremiumDashInterviewPrepLearningContent.e1d9d61fb2d9b7f0c567907d9a514dd0`, `voyagerPremiumDashMyPremiumFlow.3fb0e3bc5dac059e088b32f60df9bc4c`, `voyagerPremiumDashProfileKeySkills.a196661d879ca9c8f94dd0a7b2fcc728`, `voyagerPremiumDashUpsellSlotContent.b76bd778d2ea92bb66df522f5b232531`.
Response fields: `doFeatureContentIdentityDashProfileFeaturedItemCards`, `doReorderIdentityDashProfileComponents`, `doSaveIdentityDashProfileComponents`, `doSubmitFormPremiumDashCustomButtonFormViews`, `identityDashGameEntryPointsByTypes`, `identityDashProfileCardsByWidgetRecommendations`, `identityDashProfileComponentsBySectionType`, `identityDashProfileGeneratedSuggestionViewsByViewer`, `identityDashProfilesById`, `organizationDashInformationCalloutByOrganizationalPageAndContext`, `premiumDashAnalyticsFilterClustersByAnalyticsEntity`, `premiumDashAssessmentsBySlug`, `premiumDashCustomUpsellSlotContentById`, `premiumDashFeatureAccessByFeatureAccessTypes`, `premiumDashInterviewPrepLearningContentById`, `premiumDashMyPremiumFlow`, `premiumDashProfileKeySkillsByProfile`, `premiumDashUpsellSlotContentByCompany`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsEntityUrnUnionForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/hiring/OrganizationMemberVerification;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/GameEntryPoint;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileGeneratedSuggestionView;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Card;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/Component;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ComponentsCollectionMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/PagedListComponent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/callout/InformationCallout;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/callout/InformationCalloutContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/FeatureAccess;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumCustomUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/Assessment;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/assessments/QuestionResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/custombutton/CustomButtonFormActionResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/interviewprep/InterviewPrepLearningContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/mypremium/MyPremiumFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/profile/ProfileKeySkills;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchFilterCluster;`, `Lcom/linkedin/android/pegasus/gen/batch/BatchCreateBuilder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/restli/common/CollectionMetadata;`, `Lcom/linkedin/android/premium/analytics/filter/PremiumAnalyticsFilterRepository$FetchFiltersArgs;`, `Lcom/linkedin/android/profile/components/view/ProfileDetailScreenArguments;`. See the model inventory for field types.

<a id="5641e0c9469e98a4"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$1;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="9020731d901ee7f5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$1;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="3f601b0ac99515f3"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileEditFormType` | `register:v8` | Unknown |
| `profileEntityUrn` | `register:v7` | Unknown |
| `skillUrn` | `register:v3` | Unknown |

Persisted queries: `voyagerIdentityDashProfileEditFormPages.36b7b4c4d54b19d1676e46838b13f994`, `voyagerIdentityDashProfileEditFormPages.80da089effd650ff8f6fb0cb14c18e3e`.
Response fields: `identityDashProfileEditFormPagesByPreFillWithSkill`, `identityDashProfileEditFormPagesByProfileEditFormType`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileFormEntryPoint$Builder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$1;`. See the model inventory for field types.

<a id="75e883de920c1e02"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$3;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;IIIILjava/lang/String;JLjava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="6b435f8da71636f0"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$3;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `certId` | `register:v8` | Unknown |
| `certUrl` | `register:v8` | Unknown |
| `expirationMonth` | `register:v3` | Unknown |
| `expirationYear` | `register:v5` | Unknown |
| `issueMonth` | `register:v6` | Unknown |
| `issueYear` | `register:v4` | Unknown |
| `name` | `register:v3` | Unknown |
| `organizationId` | `register:v2` | Unknown |
| `organizationName` | `register:v2` | Unknown |

Persisted queries: `voyagerIdentityDashProfileEditFormPages.7ac4581ab2569c989f022e82853830be`.
Response fields: `identityDashProfileEditFormPagesByCertificationFormData`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPage;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="cdbcee1da396310f"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$4;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;JLjava/lang/String;JJLjava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="db2db1a8f383b7ee"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$4;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `title` | `register:v2` | Unknown |
| `companyId` | `register:v3` | Unknown |
| `companyName` | `register:v2` | Unknown |
| `employmentTypeId` | `register:v4` | Unknown |
| `geoId` | `register:v8` | Unknown |
| `geoName` | `register:v2` | Unknown |

Persisted queries: `voyagerIdentityDashProfileEditFormPages.f29e7f2bbea69ca65e1c051248102949`.
Response fields: `identityDashProfileEditFormPagesByPositionFormData`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPage;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="e8aaf910525df99c"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$7;-><init>(Lcom/linkedin/android/premium/uam/redeem/AtlasRedeemRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/RedeemType;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/TrackingContextForInput;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="7686a949abe1e36b"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$7;-><init>(Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/util/ArrayList;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/gen/avro2pegasus/events/common/identity/ProfileFormEntryPoint;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)V
```


<a id="ebe81cae274a5d6d"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository$7;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `encryptedData` | `register:v8` | Unknown |
| `redeemType` | `register:v7` | Unknown |
| `planType` | `register:v6` | Unknown |
| `priceValidationHash` | `register:v5` | Unknown |
| `trackingContext` | `register:v4` | Unknown |
| `currency` | `register:v3` | Unknown |
| `formElementInputs` | `register:v7` | Unknown |
| `recipientUrn` | `register:v6` | Unknown |
| `initialFlowEntryPoint` | `register:v3` | Unknown |
| `previousRecommendationUrn` | `register:v5` | Unknown |
| `recommendationRequestUrn` | `register:v1` | Unknown |

Persisted queries: `voyagerIdentityDashProfileEditFormPages.cbd765d6a9c1aa4bad8ae672a21a6fe2`, `voyagerPremiumDashPremiumRedeemFlow.611fa371a252840362d44f8f82dd2743`.
Response fields: `doRedeemPremiumDashPremiumRedeemFlow`, `doSaveRecommendationIdentityDashProfileEditFormPages`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPageSaveResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/redeem/PremiumRedeemResult;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="f2a9090d10b53bec"></a>

## fetchNextBestActionPage

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;->fetchNextBestActionPage(Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileNextBestActionPageType;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEntityUnionForWrite;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/PreviousPageActionForInput;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileNextBestActionPageType;)Landroidx/lifecycle/LiveData;
```


<a id="232c12ebe90f9293"></a>

## fetchProfileEditFormPageLiveData

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;->fetchProfileEditFormPageLiveData(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/LiveData;
```


<a id="3c73a4e9f459886f"></a>

## postFormResponses

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/ProfileAddEditRepository;->postFormResponses(Lcom/linkedin/android/architecture/clearable/ClearableRegistry;Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/gen/avro2pegasus/events/common/identity/ProfileFormEntryPoint;)Landroidx/lifecycle/LiveData;
```


<a id="7dd3020c6a98f517"></a>

## onLoadWithArgument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/ProfileEditFormGaiFeature$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pages/orgpage/viewwrapper/PagesViewWrapperFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/edgeinsightsanalytics/AnalyticsFilterQueryForInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/MessagingTypeaheadType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/pages/ViewContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/SearchClusterCollectionMetadata;`, `Lcom/linkedin/android/profile/components/view/InlineVerificationComponentFeature$VerificationComponentArguments;`, `Lcom/linkedin/android/profile/edit/ProfileEditFormGaiFeature$ProfileGeneratedSuggestionInput;`, `Lcom/linkedin/android/revenue/videocpc/SponsoredVideoArgumentData$UpdateArgumentData;`. See the model inventory for field types.

<a id="574d327a9ab46200"></a>

## access$400

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileEditFormPageClickListeners;->access$400(Lcom/linkedin/android/profile/edit/ProfileEditFormPageClickListeners;Lcom/linkedin/android/profile/edit/ProfileEditFormPageViewData;Lcom/linkedin/android/profile/edit/ProfileEditFormViewModelInterface;Lcom/linkedin/android/profile/components/namepronunciation/ProfileNamePronunciationFeature;Lcom/linkedin/android/profile/edit/view/databinding/ProfileEditFormPageLayoutBinding;Lcom/linkedin/gen/avro2pegasus/events/common/identity/ProfileFormEntryPoint;Ljava/lang/String;ZZZLcom/linkedin/android/profile/edit/ProfileEditFormPageFeature;Lcom/linkedin/android/profile/edit/ProfileEditFormPageRecommendationFeature;Z)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttribute;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageAttributeData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ux/EntityLockupViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileEditFormPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/RecommendationInitiationContext;`, `Lcom/linkedin/android/pegasus/merged/gen/common/IntegerRange;`, `Lcom/linkedin/android/profile/edit/ProfileEditFormPageRecommendationFeature$RecommendationFormPageData;`. See the model inventory for field types.

<a id="85aa199d00131aa0"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileEditFormPageFeature$$ExternalSyntheticLambda2;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/EntityInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElement;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInputValue;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/SaveState;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/profilebuilder/ProfileBuilderSection;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/learning/LearningCourse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumSurveyFlow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumSurveyForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/CloseProjectAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/ConfirmationDialog;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/DialogCTA;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityAction;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityActionDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/EntityResultViewModel;`, `Lcom/linkedin/android/premium/uam/chooser/PremiumMultiStepSurveyPresenter;`, `Lcom/linkedin/android/premium/uam/welcomeflow/atlas/AtlasWelcomeFlowFeature;`, `Lcom/linkedin/android/search/serp/SearchResultsSaveActionViewData;`, `Lcom/linkedin/android/search/serp/entitycards/SearchResultsEntityProfileActionViewData;`, `Lcom/linkedin/android/sharing/compose/dash/ShareData;`, `Lcom/linkedin/android/sharing/pages/compose/ShareComposeData;`. See the model inventory for field types.

<a id="c4ad33774d54bdf2"></a>

## submitFormResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileEditFormPageFeature;->submitFormResponse(Ljava/util/ArrayList;Lcom/linkedin/android/profile/edit/treasury/ProfileEditFormPageTreasuryFeature;Lcom/linkedin/gen/avro2pegasus/events/common/identity/ProfileFormEntryPoint;ZZ)V
```


<a id="f8fbe44e70de002d"></a>

## deleteAndObserveResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileEditFormPagePostObserverUtil;->deleteAndObserveResponse(Lcom/linkedin/android/profile/edit/ProfileEditFormPageFeature;Lcom/linkedin/android/profile/edit/view/databinding/ProfileEditFormPageLayoutBinding;)V
```


<a id="904e1a12bf5e20d1"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileEditFormTreasurySectionPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```

Path/URL literals (presence does not prove endpoint use): `https://linkedin.com/help/linkedin/answer/a1516731`.

<a id="c1a4e77f5a2133e6"></a>

## showSubmissionErrorMessage

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileEditUtils;->showSubmissionErrorMessage(Landroid/app/Activity;Lcom/linkedin/android/infra/shared/BannerUtil;Ljava/lang/Throwable;)V
```


<a id="d0d82f24bccba975"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/ProfileSectionAddEditFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/premium/PremiumUpsellSlotType;`. See the model inventory for field types.

<a id="80e55a25be966e3a"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/ProfileTreasuryEditModelUtilsKt$CAREER_BREAK$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="32de20b9b359b65e"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/ProfileTreasuryEditModelUtilsKt$CERTIFICATION$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="ebe6db6e1d647e3b"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/ProfileTreasuryEditModelUtilsKt$EDUCATION$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="2c162d3b725ed5b8"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/ProfileTreasuryEditModelUtilsKt$HONOR$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="803c288ad3618665"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/ProfileTreasuryEditModelUtilsKt$POSITION$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="3196ff81b7c951b7"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/ProfileTreasuryEditModelUtilsKt$POSITION_PROMOTION$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="a771f5153c009777"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/ProfileTreasuryEditModelUtilsKt$PROJECT$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="2b6e8b8e56e23ba0"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/ProfileTreasuryEditModelUtilsKt$VOLUNTEER$2;->invoke(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="bdab93374a574d31"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/a2p/ProfileEditFormPageA2PFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="ccd1517116d1ab60"></a>

## maybeExecuteOneUpdate

DEX: `classes6.dex`. Return: `androidx.lifecycle.MutableLiveData`.

```text
Lcom/linkedin/android/profile/edit/builder/ProfileBuilderRequestManagerImpl;->maybeExecuteOneUpdate(Lcom/linkedin/android/profile/edit/builder/ProfileBuilderEntityUpdate;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/MutableLiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `build(register:v2)` | Unknown |

Persisted queries: `voyagerIdentityDashPrivacySettings.43046114a61444f7c7201c1d4d59db99`, `voyagerIdentityDashProfiles.66a32ab40aa50d326db12702b624de71`.
Response fields: `identityDashProfilesByMe`, `updateIdentityDashPrivacySettings`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PrivacySettingsForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/SkillForCreate$Builder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="99f369fce0423ab8"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/builder/ProfileBuilderReviewPresenter$getClickableSpanned$1;-><init>(Ljava/lang/String;Lcom/linkedin/android/profile/edit/builder/ProfileBuilderReviewPresenter;Lcom/linkedin/android/litrackinglib/metric/Tracker;[Lcom/linkedin/android/tracking/v2/event/CustomTrackingEventBuilder;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a529062/`.

<a id="da4f5ba8598c2e41"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/builder/ProfileBuilderReviewPresenter$getClickableSpanned$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a529062/`.

<a id="033a2dc64aaada24"></a>

## fetchNextSection

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/builder/ProfileBuilderStateTransitionManager;->fetchNextSection(Lcom/linkedin/android/profile/edit/builder/StepState;Lcom/linkedin/android/profile/edit/builder/ProfileBuilderStepTransitionInput;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/profilebuilder/BuilderSectionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/profilebuilder/ProfileBuilderSection;`, `Lcom/linkedin/android/profile/edit/builder/ProfileBuilderEntityData$TextEntity;`. See the model inventory for field types.

<a id="4e327d04ee62c713"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/edit/builder/ProfileBuilderStepsFeature$$ExternalSyntheticLambda1;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/typeahead/TypeaheadViewModel;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="da8347cb20fc7377"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/nextbestaction/ProfileNextBestActionFragment$$ExternalSyntheticLambda1;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/profile/edit/nextbestaction/ProfileEditFormPageNextBestActionFeature;`. See the model inventory for field types.

<a id="6376da97f4c134b3"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository$fetchR2pSkillsExperienceEntity$1;-><init>(Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;I)V
```


<a id="f29cd860ba006afa"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository$fetchR2pSkillsExperienceEntity$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerIdentityDashResumeProfileEntities.46c22c2acde82e16f4d0368646755223`, `voyagerIdentityDashResumeProfileEntities.46ee9fe8e202850cb2d514f49cb998af`, `voyagerIdentityDashResumeProfileEntities.77ee1340928a174b908a7280ed30bfb9`.
Response fields: `identityDashResumeProfileEntitiesByEducations`, `identityDashResumeProfileEntitiesByPositions`, `identityDashResumeProfileEntitiesBySkills`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/resume/ResumeProfileEntity;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="8e2ff26f1574f154"></a>

## fetchR2pEducationExperienceEntity

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository;->fetchR2pEducationExperienceEntity(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="ae3db28ecc5faa7f"></a>

## fetchR2pPositionExperienceEntity

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository;->fetchR2pPositionExperienceEntity(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="34961d7ce30a4604"></a>

## saveR2pResumeProfileDocument

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository;->saveR2pResumeProfileDocument(Lcom/linkedin/android/tracking/v2/event/PageInstance;Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="216aa046f7189901"></a>

## inferR2POnboardingErrorType

DEX: `classes6.dex`. Return: `com.linkedin.android.profile.edit.resumetoprofile.onboarding.ResumeToProfileOnboardingErrorType`.

```text
Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileTransformerUtils;->inferR2POnboardingErrorType(Lcom/linkedin/android/architecture/data/Resource;)Lcom/linkedin/android/profile/edit/resumetoprofile/onboarding/ResumeToProfileOnboardingErrorType;
```


<a id="44298e54cd6596e7"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/resumetoprofile/edit/ResumeToProfileEditFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Landroid/os/Bundle;Lcom/linkedin/android/infra/CachedModelStore;Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository;Lcom/linkedin/android/profile/edit/BaseProfileAddEditRepository;Lcom/linkedin/android/profile/components/PrivacySettingsRepository;Lcom/linkedin/android/profile/edit/resumetoprofile/edit/ResumeToProfileEditPagerItemTransformer;Lcom/linkedin/android/profile/edit/resumetoprofile/edit/ResumeToProfileEditFooterTransformer;Lcom/linkedin/android/profile/edit/resumetoprofile/edit/ResumeToProfileExperienceEntityTransformer;Lcom/linkedin/android/profile/edit/resumetoprofile/edit/ResumeToProfileEditTransformer;Lcom/linkedin/android/profile/edit/ProfileEditFormPageTransformer;Lcom/linkedin/android/forms/FormsSavedState;Lcom/linkedin/android/litrackinglib/metric/Tracker;Lcom/linkedin/android/profile/components/ProfileRefreshSignaler;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/infra/savedstate/SavedState;Lcom/linkedin/android/infra/lix/LixHelper;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/resume/ResumeProfile;`. See the model inventory for field types.

<a id="5a3249c2e37b9d98"></a>

## access$handleResumeAmbryIdUpload

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/resumetoprofile/onboarding/ResumeToProfileFeature;->access$handleResumeAmbryIdUpload(Lcom/linkedin/android/profile/edit/resumetoprofile/onboarding/ResumeToProfileFeature;Lcom/linkedin/android/architecture/data/Resource;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/resume/ResumeProfile;`. See the model inventory for field types.

<a id="cfa43736678e8d08"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdControlsFeature;-><init>(Lcom/linkedin/android/profile/edit/selfid/SelfIdControlsTransformer;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository;)V
```


<a id="b694eb0dc17fc947"></a>

## clickDeleteDialogButton

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdFormPageDeleteButtonPresenter;->clickDeleteDialogButton(Z)V
```


<a id="26c229e7bff3795a"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdFormPagePresenter$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/image/ImageViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/Update;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/metadata/UpdateMetadata;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/NetworkVisibilitySetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/NetworkVisibilitySetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PhotoFrameBanner;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/SelfIdentificationForm;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/selfid/SelfIdentificationControlCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/lego/ActionCategory;`, `Lcom/linkedin/android/profile/components/games/postgame/GameLeaderboardCardViewData;`, `Lcom/linkedin/android/profile/components/games/postgame/GamesPostExperienceViewData;`, `Lcom/linkedin/android/profile/components/view/ProfileEntityPileLockupComponentContentViewData$EntityPile;`, `Lcom/linkedin/android/profile/edit/nextbestaction/ProfileEditFormPageNextBestActionFeature;`, `Lcom/linkedin/android/profile/edit/resumetoprofile/edit/ResumeToProfileSkillEntityViewData;`, `Lcom/linkedin/android/profile/edit/resumetoprofile/onboarding/ResumeToProfileReviewFragmentViewData;`, `Lcom/linkedin/android/profile/edit/shareableTrigger/ProfileFormShareableTriggerPreviewViewData;`. See the model inventory for field types.

<a id="311af629aab02d2a"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/Object;Ljava/lang/Object;I)V
```


<a id="451192a7066d9477"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/architecture/rumtrack/RumContextHolder;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/Object;Lcom/linkedin/android/tracking/v2/event/PageInstance;I)V
```


<a id="b166e6543f48d858"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="e8de3d0e6b9c8ff0"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/profile/edit/builder/ProfileBuilderRepository;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="d7970ff1585acebe"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="b3888479691dd7a6"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/profile/edit/resumetoprofile/ResumeToProfileRepository;Ljava/util/ArrayList;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="4a7dafd53f7364eb"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/profile/edit/treasury/TreasuryItemRepositoryImpl;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="83e3c3e8fcb54ec7"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/profile/edit/treasury/TreasuryItemRepositoryImpl;Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMediaForUpdateWithId;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="d67bf4134ab77de3"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/profile/recentactivity/ProfileContentFirstRecentActivityRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="51902a6166e5b0c0"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/profile/verification/ProfileVerificationRepository;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/VerifiedInfoUseCase;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="219e82c219a112e5"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/profile/verification/ProfileVerificationRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="c182aa12eb877009"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/publishing/reader/ArticleReaderRepositoryImpl;Lkotlin/text/Regex$$ExternalSyntheticLambda1;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="d80b398df1e23dbe"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/search/starter/typeahead/SearchTypeaheadRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="96ef501d9da76811"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/sharing/framework/UGCPostRepositoryImpl;Ljava/util/List;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="76ba0d4f323668ae"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/sharing/pages/schedulepost/SchedulePostDetailRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;Ljava/lang/String;)V
```


<a id="f5541447f4a61abb"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/trust/intervention/InterventionRepository;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="a696b9490923520a"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/trust/intervention/InterventionRepository;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="985a8c77f981178e"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/trust/reporting/ReportingFormPageRepository;Lcom/linkedin/android/datamanager/DataManager;Lorg/json/JSONObject;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="1dce9282092b8f88"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/typeahead/pages/TypeaheadPagesCompetitorsEditRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="41a5d0b609bb8f55"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/typeahead/pages/TypeaheadPagesFollowRepository;Lcom/linkedin/android/datamanager/DataManager;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="690353ac51cd2e6d"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Lcom/linkedin/android/verification/entrypoint/VerificationEntryPointRepositoryImpl;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/verifications/VerificationEntryPoint;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="b4d6733adac8a539"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;-><init>(Ljava/lang/String;Lcom/linkedin/android/pegasus/gen/common/JsonModel;Lcom/linkedin/android/sharing/pages/shareboxinitialization/ShareboxInitRepository;Lcom/linkedin/android/tracking/v2/event/PageInstance;Lcom/linkedin/android/infra/data/FlagshipDataManager;)V
```


<a id="149f60465716feab"></a>

## getDataManagerRequest

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/profile/edit/selfid/SelfIdRepository$2;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `verificationEntryPoint` | `register:v15` | Unknown |
| `vieweeUrn` | `register:v1` | Unknown |
| `follower` | `register:v11` | Unknown |
| `followees` | `register:v14` | Unknown |
| `typeahead` | `register:v11` | Unknown |
| `trustInterventionPageUrn` | `toString(register:v14)` | Unknown |
| `interventionPageUrn` | `register:v14` | Unknown |
| `shareUrn` | `toString(register:v14)` | Unknown |
| `shareUrns` | `register:v14` | Unknown |
| `verifiedInfoUseCase` | `register:v15` | Unknown |
| `profileUrn` | `toString(register:v14)` | Unknown |
| `vanityName` | `register:v14` | Unknown |
| `entity` | `register:v11` | Unknown |
| `profileTreasuryMediaUrn` | `toString(register:v11)` | Unknown |
| `resumeProfileEntityUrns` | `register:v1` | Unknown |
| `ambryId` | `register:v14` | Unknown |
| `entities` | `register:v11` | Unknown |
| `formElementInputs` | `toFormElementInputForInputList(register:v11)` | Unknown |

Central routes: `LEARNING_COURSES`, `TRUST_DASH_CONTENT_REPORTING_FORM`.
Persisted queries: `voyagerContentcreationDashShareDetails.95e4ec6a70a887d319e2cef4fca4700a`, `voyagerContentcreationDashShares.6fc7c2a2cc5151c287f05d5e3a6303a3`, `voyagerIdentityDashOpenToCards.49e2ab20c0f7885db393d59380a70cdc`, `voyagerIdentityDashProfileSkills.98d603f347a4cc40d60ae87cdfa465f4`, `voyagerIdentityDashProfileTreasuryMedia.9cd6e88ecdbcec476e9f8c6554675a65`, `voyagerIdentityDashProfileTreasuryMedia.c09dd3ecadfc588cb50bb60e9963ba1a`, `voyagerIdentityDashProfileVerifiedInfo.ab9a7bce24ed75cbff1e76f9e235c35c`, `voyagerIdentityDashProfiles.1878a04e453e60d21f23979a99a03db3`, `voyagerIdentityDashProfiles.87ae84a8776ba4cbedcb84ebcf12c810`, `voyagerIdentityDashResumeProfile.cbc9bb238a54f936846ba6d1d81c8c03`, `voyagerIdentityDashResumeProfile.f0f9fabde93b57b3084d9de5d62b3136`, `voyagerIdentityDashSelfIdentification.f49fe322f8d32318ae20cd23fb9884c8`, `voyagerJobsDashSkillAssessmentCards.79c0b4d827ad35a48459c406d7a0cab1`, `voyagerOrganizationDashOrganizationalPageFollow.1e3d1091067bdce3672e661b56e40c42`, `voyagerTrustDashInterventionPage.8fc775d4296d6fdee6237c914ac56bb3`, `voyagerTrustDashPolicyEducation.933c22ec49003e37a7c5667f18821235`, `voyagerTrustDashVerificationEntryPointPages.cf2e745bebd5f452a075ced2c7033f32`.
Response fields: `contentcreationDashShareDetailsByShareUrn`, `doResolvePolicyEducationTrustDashPolicyEducation`, `doSaveResumeIdentityDashResumeProfile`, `doSaveResumeToProfileV2IdentityDashResumeProfile`, `doSaveV2IdentityDashSelfIdentification`, `identityDashOpenToCardsByTopCard`, `identityDashProfileTreasuryMediaById`, `identityDashProfileVerifiedInfoByVerifiedInfoUseCase`, `identityDashProfilesById`, `identityDashProfilesByMemberIdentity`, `jobsDashSkillAssessmentCardsByTypeahead`, `organizationDashOrganizationalPageFollowByFollowStates`, `trustDashInterventionPageById`, `trustDashVerificationEntryPointPagesByVerificationEntryPoint`, `updateIdentityDashProfileTreasuryMedia`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Share;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareDetail;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/Sharebox;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileVerifiedInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/opento/OpenToCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/resume/ResumeProfile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponse;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/SkillAssessmentCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/OrganizationalPageFollow;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/search/TypeaheadUseCase;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/MultiStepFormPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/interventions/TrustInterventionPage;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/verifications/entrypoint/VerificationEntryPointPage;`, `Lcom/linkedin/android/pegasus/gen/actionresponse/ActionResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/common/JsonModel;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`, `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.

<a id="2e6902ef53cb2188"></a>

## fetchProfileViewModelResponseAfterEdit

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/treasury/ProfileEditFormPageTreasuryFeature;->fetchProfileViewModelResponseAfterEdit(Lcom/linkedin/android/architecture/data/Resource;Lcom/linkedin/android/pegasus/gen/common/Urn;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponseUseCase;`, `Lcom/linkedin/android/profile/edit/TreasuryUseCase;`. See the model inventory for field types.

<a id="51ef46f0ca2f9b6e"></a>

## postTreasury

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/treasury/ProfileEditFormPageTreasuryFeature;->postTreasury(Lcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`. See the model inventory for field types.

<a id="31a946ec37c4ade6"></a>

## postTreasuryCreateDeleteAndReorderSequentially

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/treasury/ProfileEditFormPageTreasuryFeature;->postTreasuryCreateDeleteAndReorderSequentially(Lcom/linkedin/android/pegasus/gen/common/Urn;Ljava/util/List;Ljava/util/ArrayList;Ljava/util/List;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="a525ded72c4c1db1"></a>

## $r8$lambda$b9nMBHzcMVW02JsFXXkEAfEh0e8

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/treasury/ProfileTreasuryItemEditFeature;->$r8$lambda$b9nMBHzcMVW02JsFXXkEAfEh0e8(Lcom/linkedin/android/profile/edit/treasury/ProfileTreasuryItemEditFeature;Lcom/linkedin/android/architecture/data/Resource;)Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfileViewModelResponseUseCase;`. See the model inventory for field types.

<a id="67eb01af378f1be0"></a>

## setTreasury

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/treasury/ProfileTreasuryItemEditFeature;->setTreasury(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ExternalUrlPreview;Ljava/lang/String;ILcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/media/framework/Media;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMediaForCreate$Builder;`. See the model inventory for field types.

<a id="8aea162239160e60"></a>

## updateTreasuryMedia

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/treasury/ProfileTreasuryItemEditFeature;->updateTreasuryMedia(Ljava/lang/String;Lcom/linkedin/android/media/framework/Media;IILcom/linkedin/android/pegasus/gen/common/Urn;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMediaForUpdate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMediaForUpdateWithId$Builder;`, `Lcom/linkedin/android/profile/edit/treasury/ProfileTreasuryItemEditFeature;`. See the model inventory for field types.

<a id="4ef1de071fbdd53a"></a>

## onChanged

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/treasury/ProfileTreasuryItemEditFragment$$ExternalSyntheticLambda0;->onChanged(Ljava/lang/Object;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/merged/gen/common/Locale;`, `Lcom/linkedin/android/profile/edit/treasury/ProfileTreasuryItemEditFragment;`, `Lcom/linkedin/android/profile/edit/treasury/TreasuryEditData;`. See the model inventory for field types.

<a id="72cd6793c6777b26"></a>

## deleteTreasuryMedia

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/treasury/TreasuryItemRepositoryImpl;->deleteTreasuryMedia(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="1f2a4017812ed7f0"></a>

## fetchSingleTreasury

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/edit/treasury/TreasuryItemRepositoryImpl;->fetchSingleTreasury(Lcom/linkedin/android/pegasus/gen/common/Urn;Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/lifecycle/LiveData;
```


<a id="6475f796ed0a049c"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/edit/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="fd3f31f94d4ce18f"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/profile/edit/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="dd16e6bbf7ff2baa"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerDashGeo.3181bcf43a44575f2af7923d60e4db01`, `voyagerFeedDashGameUpdates.eaee02887eaf2c42d91da3df98924bdd`, `voyagerFeedDashProfileUpdates.3244128a82854998964389e24bfaa69d`, `voyagerFeedDashProfileUpdates.5cc799b7ff273219b7fa9e21c08978a1`, `voyagerIdentityDashGameConnectionFavorites.2cca874ddd0736bc387102e779bf3b09`, `voyagerIdentityDashGameConnectionFavorites.89e661066184dbe015fb834d1d57a4be`, `voyagerIdentityDashGameConnectionFavorites.bcad87719edfef7d7aedcded36d0a97c`, `voyagerIdentityDashGameConnectionReactions.19cc6dc865aa273a8b5c9d6129e59d3d`, `voyagerIdentityDashGameConnectionReactions.518e9e5212da5ac3cb04b754c4b2d446`, `voyagerIdentityDashGameConnectionReactions.68cf2959793266d44715499b75f61994`, `voyagerIdentityDashGameConnectionReactions.a6c5e2d011a3ca688b9b285e0e4c69cb`, `voyagerIdentityDashGameConnectionReactions.b14f20ba1b5d381788249c33dfd38442`, `voyagerIdentityDashGameConnectionsEntities.691cde7cb8ecc7267514874596207831`, `voyagerIdentityDashGameConnectionsEntities.77d13075f0531c11633ac86e4b3e4027`, `voyagerIdentityDashGameConnectionsEntities.7db5bd127942dab6a9baa74bcb324ebd`, `voyagerIdentityDashGameConnectionsEntities.91e973299b4fec1da1a38ad858283fc6`, `voyagerIdentityDashGameConnectionsEntities.b0da4734621d9a5ba0dad6a623dfb495`, `voyagerIdentityDashGameConnectionsLeaderboard.badf8445c7b5d6589cb0a0e6e3172bda`, `voyagerIdentityDashGameEndPage.432ed397d560cfe6544e96b17b30747b`, `voyagerIdentityDashGameEndPage.4bfe88bf4badc74d81bc5a9d2ce3abd3`, `voyagerIdentityDashGameEntryPoints.2cc82727b49435bd38c227d0a964486a`, `voyagerIdentityDashGameLeaderboard.a704e31b5b3f3a4cc60cf9cd66cb0a6f`, `voyagerIdentityDashGameLeaderboard.f0d4e9b7e6789aa618726eef93a7b6ce`, `voyagerIdentityDashGamePages.1a84fdf8ef62d7b0b7511f376457b00c`, `voyagerIdentityDashGamePlayers.c475be2958d9169ade111a13dea217f7`, `voyagerIdentityDashGames.577787a32cb826978dc7fd068377bd1c`, `voyagerIdentityDashGames.67a4ea725079f57d34c6452c401c2391`, `voyagerIdentityDashInlineVerification.457eab64fc49e140e3f08096002af503`, `voyagerIdentityDashInlineVerification.699f5cdaaa81b813e0df83bd1bcde990`, `voyagerIdentityDashInlineVerification.7e9c482039300305030f889ceaa3f187`, `voyagerIdentityDashOpenToCards.3c6bebaf8879676cf1470ec4990b20ae`, `voyagerIdentityDashOpenToCards.49e2ab20c0f7885db393d59380a70cdc`, `voyagerIdentityDashPhotoFrameBanner.2f0e3ae04fad31b8d32a721080f51799`, `voyagerIdentityDashPlayerGameSettings.1cfc60027522b21174a5c11ee7c3651d`, `voyagerIdentityDashPlayerGameSettings.732910e29147793563d810f4e271f8e6`, `voyagerIdentityDashPrivacySettings.0bb19c6adec82b75da5594c925faf3ee`, `voyagerIdentityDashPrivacySettings.43046114a61444f7c7201c1d4d59db99`, `voyagerIdentityDashProductFormSection.581ede8f04d41194e8c6236bdd29c910`, `voyagerIdentityDashProfileBuilderSections.42ebe08c712be9c65be633393add7ac2`, `voyagerIdentityDashProfileCards.4077d087e92185ad9e7080515e5f19b1`, `voyagerIdentityDashProfileCards.7795253f5c2e0f483420f99d3e0ea05c`, `voyagerIdentityDashProfileCards.7c9a7a64b7a338415bf6d05ea8f358e7`, `voyagerIdentityDashProfileCards.97261cde2902cd975ba91ae52bfc3127`, `voyagerIdentityDashProfileCards.b3854b2582c030d57c92d44bad10bdde`, `voyagerIdentityDashProfileCards.bf4680dacf822d868ab0b5f4d43a4aea`, `voyagerIdentityDashProfileComponents.4d8c0decb1483bab947f7bbaba1c3107`, `voyagerIdentityDashProfileComponents.5843a2de9f297c898bc3d863a5b7eb69`, `voyagerIdentityDashProfileComponents.765844901210341877cd57b4f2afe25f`, `voyagerIdentityDashProfileComponents.9463e430f904dd114fe856c8f23008ff`, `voyagerIdentityDashProfileEditFormPages.174c17540c01e2b44a2d622dd77baa46`, `voyagerIdentityDashProfileEditFormPages.36b7b4c4d54b19d1676e46838b13f994`, `voyagerIdentityDashProfileEditFormPages.7ac4581ab2569c989f022e82853830be`, `voyagerIdentityDashProfileEditFormPages.80da089effd650ff8f6fb0cb14c18e3e`, `voyagerIdentityDashProfileEditFormPages.c10b00ac26661749070fcc9988e5ed70`, `voyagerIdentityDashProfileEditFormPages.cbd765d6a9c1aa4bad8ae672a21a6fe2`, `voyagerIdentityDashProfileEditFormPages.f29e7f2bbea69ca65e1c051248102949`, `voyagerIdentityDashProfileEditFormPages.f80676fda0cbd0988531d04407946767`, `voyagerIdentityDashProfileEditFormPages.fb01e592800953eaa728cb21241a8323`, `voyagerIdentityDashProfileEducations.2f53e74bf4628adfaa651188bba767ea`, `voyagerIdentityDashProfileFeaturedItemCards.940e5e32b12f38c40d5f5c2fde3e977c`, `voyagerIdentityDashProfileFeaturedItemCards.c6959120e13dbf3a9ad5f5e198f3310d`, `voyagerIdentityDashProfileFeaturedItemCards.cc7895960094e2209338728435675f9c`, `voyagerIdentityDashProfileGoals.1c62ac608c59fecc62def9b204cfcb2b`, `voyagerIdentityDashProfileNextBestActionPages.07909117e8f9ffb5b13ddb9926ca3b4d`, `voyagerIdentityDashProfilePagedListComponents.5362a513e162156fa1a142cae7e0df71`, `voyagerIdentityDashProfilePhotoFrames.8d27e9e31d101e3c14cc60fc5e618cfe`, `voyagerIdentityDashProfilePositions.9ccec26be2b2c99f3bcf197cab095b76`, `voyagerIdentityDashProfileSkills.98d603f347a4cc40d60ae87cdfa465f4`, `voyagerIdentityDashProfileTopVoiceBadgeDetails.aafcc61c17c4dcf3efbb903ea000a426`, `voyagerIdentityDashProfileTreasuryMedia.07f52a35fb0793b9f64f997e0ff8e033`, `voyagerIdentityDashProfileTreasuryMedia.11a23f65e03121322cadde86d9b84eed`, `voyagerIdentityDashProfileTreasuryMedia.48a6d4755eaa8dd6407a650f31ae332a`, `voyagerIdentityDashProfileTreasuryMedia.9cd6e88ecdbcec476e9f8c6554675a65`, `voyagerIdentityDashProfileTreasuryMedia.c09dd3ecadfc588cb50bb60e9963ba1a`, `voyagerIdentityDashProfileTreasuryMedia.d73d89a5009dfee0c3ed8a2d2a7d42a4`, `voyagerIdentityDashProfileTreasuryMedia.f1aa7e24f18d82ca20241a522059cd43`, `voyagerIdentityDashProfileTypeaheadFormSuggestionViewModels.7980424ff29d00d2aee8767860705888`, `voyagerIdentityDashProfileVerifiedInfo.ab9a7bce24ed75cbff1e76f9e235c35c`, `voyagerIdentityDashProfileViewModelResponses.0f5617224b0230fd1a504119c4ef666f`, `voyagerIdentityDashProfiles.1adcc390339f2f37e7c8904f6f52a164`, `voyagerIdentityDashProfiles.5efd433e7b85341ef8c04249ce581ae1`, `voyagerIdentityDashProfiles.6a51780adf5e394f54d8df01b916dce8`, `voyagerIdentityDashProfiles.b0bf8b2acbad301f910d208c9b87c505`, `voyagerIdentityDashProfiles.f35bfc1b003ef672ba4015c0c74e2e72`, `voyagerIdentityDashRecommendationRequests.e1e467a8a71abb92e377fc13308556b8`, `voyagerIdentityDashRecommendations.696e7b4b9a0b8d5cdb380be0b554bb08`, `voyagerIdentityDashRecommendations.98c68c7c21c1d93cf446f49ae7fc2881`, `voyagerIdentityDashRecommendations.a201c8709712112bef5082f67e94f9d7`, `voyagerIdentityDashResumeProfile.cbc9bb238a54f936846ba6d1d81c8c03`, `voyagerIdentityDashResumeProfile.f0f9fabde93b57b3084d9de5d62b3136`, `voyagerIdentityDashResumeProfileEntities.46c22c2acde82e16f4d0368646755223`, `voyagerIdentityDashResumeProfileEntities.46ee9fe8e202850cb2d514f49cb998af`, `voyagerIdentityDashResumeProfileEntities.77ee1340928a174b908a7280ed30bfb9`, `voyagerIdentityDashSelfIdentification.f49fe322f8d32318ae20cd23fb9884c8`, `voyagerIdentityDashSelfIdentification.fc7795a63b1293e6bbc1a096b1a3bd5a`, `voyagerIdentityDashSelfIdentificationControls.b2983f439b83c8fbaee074e18f99f202`, `voyagerJobsDashResumes.69e90c56cf38f11bccd9f60917e63874`, `voyagerMessagingDashMessagingTypeahead.26ee688c09f98485a0761d8d40f7aecf`, `voyagerNewsDashStorylines.685a6a4399c94330004baae62dfdf893`, `voyagerOrganizationDashCompanies.dc95107ad4653bd0c926b7731a8e2507`, `voyagerOrganizationDashOrganizationalPages.217e66e3e8dda79a739db1e2567982b3`.

<a id="5b93b11d362af970"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;-><init>()V
```


<a id="e2b498e74bcf478b"></a>

## createProfileTreasuryMedia

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->createProfileTreasuryMedia(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMediaForCreate;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `entity` | `parameter:arg0` | Unknown |
| `sectionUrn` | `parameter:arg1` | Unknown |

Persisted queries: `voyagerIdentityDashProfileTreasuryMedia.d73d89a5009dfee0c3ed8a2d2a7d42a4`.
Response fields: `createIdentityDashProfileTreasuryMedia`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLEntityResponseBuilder;`. See the model inventory for field types.

<a id="9402aa3fff252f5c"></a>

## fullProfileWithEntitiesV2

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->fullProfileWithEntitiesV2(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerIdentityDashProfiles.069e83ac4609b7ab20a7240204e1ce8c`.
Response fields: `identityDashProfilesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`. See the model inventory for field types.

<a id="5ef99e4e664dc146"></a>

## gameEventOrganizationFollowingState

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->gameEventOrganizationFollowingState(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `companyUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerOrganizationDashCompanies.dc95107ad4653bd0c926b7731a8e2507`.
Response fields: `organizationDashCompaniesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`. See the model inventory for field types.

<a id="cda48f6f289faed4"></a>

## gamesFindConnectionsPlayedByGame

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->gamesFindConnectionsPlayedByGame(Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `gameUrn` | `parameter:arg2` | Unknown |
| `count` | `parameter:arg0` | Unknown |
| `start` | `parameter:arg1` | Unknown |

Persisted queries: `voyagerIdentityDashGamePlayers.c475be2958d9169ade111a13dea217f7`.
Response fields: `identityDashGamePlayersByConnectionsByGame`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/game/Player;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="205f8f1a81dfe48a"></a>

## localizedProfileWithEntitiesV2

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->localizedProfileWithEntitiesV2(Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileUrn` | `parameter:arg0` | Unknown |

Persisted queries: `voyagerIdentityDashProfiles.59d6ae638aa2ca72096dd4e4f325ef30`.
Response fields: `identityDashProfilesById`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`. See the model inventory for field types.

<a id="8cf6242423c715e8"></a>

## profileNextBestActionPages

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->profileNextBestActionPages(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileNextBestActionPageType;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/PreviousPageActionForInput;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileNextBestActionPageType;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileNextBestActionPageType` | `parameter:arg0` | Unknown |
| `previousPageAction` | `register:v0` | Unknown |
| `certificationUrn` | `register:v1` | Unknown |
| `courseUrn` | `register:v2` | Unknown |
| `educationUrn` | `register:v3` | Unknown |
| `honorUrn` | `register:v4` | Unknown |
| `languageUrn` | `register:v5` | Unknown |
| `lifeEventUrn` | `register:v6` | Unknown |
| `organizationUrn` | `register:v7` | Unknown |
| `patentUrn` | `register:v8` | Unknown |
| `positionUrn` | `register:v9` | Unknown |
| `projectUrn` | `register:v10` | Unknown |
| `publicationUrn` | `register:v11` | Unknown |
| `skillUrn` | `register:v12` | Unknown |
| `testScoreUrn` | `register:v31` | Unknown |
| `volunteerExperienceUrn` | `register:v32` | Unknown |
| `nextProfileNextBestActionPageType` | `register:v33` | Unknown |

Persisted queries: `voyagerIdentityDashProfileNextBestActionPages.07909117e8f9ffb5b13ddb9926ca3b4d`.
Response fields: `identityDashProfileNextBestActionPagesByProfileNextBestActionPageTypeV2`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/ProfileNextBestActionPage;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="dfee2758ad6eaa21"></a>

## profilePrivacySettings

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->profilePrivacySettings()Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

Persisted queries: `voyagerIdentityDashPrivacySettings.0bb19c6adec82b75da5594c925faf3ee`.
Response fields: `identityDashPrivacySettings`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PrivacySettings;`. See the model inventory for field types.

<a id="ed3f8716b890840a"></a>

## profileTreasuryMediaByEducation

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->profileTreasuryMediaByEducation(Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `educationUrn` | `parameter:arg2` | Unknown |
| `count` | `register:v3` | Unknown |
| `start` | `register:v4` | Unknown |

Persisted queries: `voyagerIdentityDashProfileTreasuryMedia.07f52a35fb0793b9f64f997e0ff8e033`.
Response fields: `identityDashProfileTreasuryMediaByEducation`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="2ee9214f30623cee"></a>

## profileTreasuryMediaByPosition

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->profileTreasuryMediaByPosition(Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `positionUrn` | `parameter:arg2` | Unknown |
| `count` | `register:v3` | Unknown |
| `start` | `register:v4` | Unknown |

Persisted queries: `voyagerIdentityDashProfileTreasuryMedia.48a6d4755eaa8dd6407a650f31ae332a`.
Response fields: `identityDashProfileTreasuryMediaByPosition`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="20621544137b284c"></a>

## profileTreasuryMediaByProfileEntity

DEX: `classes6.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLRequestBuilder`.

```text
Lcom/linkedin/android/profile/graphql/ProfileGraphQLClient;->profileTreasuryMediaByProfileEntity(Ljava/lang/Integer;Ljava/lang/Integer;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `profileEntityUrn` | `parameter:arg2` | Unknown |
| `count` | `register:v3` | Unknown |
| `start` | `register:v4` | Unknown |

Persisted queries: `voyagerIdentityDashProfileTreasuryMedia.11a23f65e03121322cadde86d9b84eed`.
Response fields: `identityDashProfileTreasuryMediaByProfileEntity`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/treasury/TreasuryMedia;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="c1a77274501bdf71"></a>

## onClick

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/photo/edit/ProfilePhotoEditFilterItemPresenter$1;->onClick(Landroid/view/View;)V
```

Model declarations: `Lcom/linkedin/android/messaging/groupchatdetail/MessagingGroupChatDetailFeature;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProvider;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/messaging/VirtualMeetingProviderType;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/124096`.

<a id="b0fa3a9a5267a8d0"></a>

## onFragmentResult

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/photo/edit/ProfilePhotoEditFilterPanelPresenter$$ExternalSyntheticLambda1;->onFragmentResult(Ljava/lang/String;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/actionresponse/StringActionResponse$Builder;`. See the model inventory for field types.

<a id="b9ebb57f1fe813dd"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/photo/edit/ProfilePhotoEditProfileFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/profile/photo/edit/ProfileUpdateArgumentData;`. See the model inventory for field types.

<a id="8e9683e940e6a4cf"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/photo/edit/ProfileSlideshowInteropFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/profile/components/ProfileRepository;Lcom/linkedin/android/infra/savedstate/SavedState;)V
```


<a id="f09ec7494c13f441"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameEditFeature;-><init>(Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Lcom/linkedin/android/profile/components/ProfileRepository;Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameRepository;Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameEditFragmentViewDataTransformer;Lcom/linkedin/android/infra/shared/MemberUtil;Lcom/linkedin/android/profile/components/ProfileRefreshSignaler;Ljava/lang/String;)V
```


<a id="de776f1e68baf4f9"></a>

## removeExistingFrameAndStatus

DEX: `classes6.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameEditFeature;->removeExistingFrameAndStatus()Landroidx/lifecycle/LiveData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfilePhotoFrame;`, `Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameEditOptionViewData;`. See the model inventory for field types.

<a id="9864a5b93888a98e"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameEditFragmentPresenter$$ExternalSyntheticLambda3;->onClick(Landroid/content/DialogInterface;I)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PhotoFrameType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfilePhotoFrame;`, `Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameEditOptionViewData;`. See the model inventory for field types.

<a id="5790524eb7c51dfc"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/photo/frameedit/ProfilePhotoFrameRepository;-><clinit>()V
```

Central routes: `PROFILE_DASH_PHOTO_FRAMES`.

<a id="998761d4f5c47c99"></a>

## getAggregateRequestBuilder

DEX: `classes6.dex`. Return: `com.linkedin.android.datamanager.MultiplexRequest$Builder`.

```text
Lcom/linkedin/android/profile/photo/view/ProfileImageViewerRepository$1;->getAggregateRequestBuilder()Lcom/linkedin/android/datamanager/MultiplexRequest$Builder;
```

Central routes: `MUX`, `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/profile/photo/view/ProfileImageViewerRepository$1;`. See the model inventory for field types.

<a id="518380f958cc1b4c"></a>

## parseAggregateResponse

DEX: `classes6.dex`. Return: `com.linkedin.android.infra.AggregateResponse`.

```text
Lcom/linkedin/android/profile/photo/view/ProfileImageViewerRepository$1;->parseAggregateResponse(Ljava/util/Map;)Lcom/linkedin/android/infra/AggregateResponse;
```

Central routes: `PROFILE_DASH`.
Model declarations: `Lcom/linkedin/android/profile/photo/view/ProfileImageViewerRepository$1;`. See the model inventory for field types.

<a id="7a83a7eb50df60a9"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/recentactivity/ProfileContentFirstRecentActivityFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`. See the model inventory for field types.

<a id="8f3c327144acdaa2"></a>

## invoke$com$linkedin$android$profile$toplevel$topcard$ProfileTopCardFeature$$ExternalSyntheticLambda1

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/toplevel/ProfileTopLevelFeature$$ExternalSyntheticLambda0;->invoke$com$linkedin$android$profile$toplevel$topcard$ProfileTopCardFeature$$ExternalSyntheticLambda1(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="1b74260c709aa35e"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/toplevel/ProfileTopLevelFeature$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/forms/FormElementInput;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModelForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/AllowedScope;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/ShareForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/VisibilityDataForCreate$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/contentcreation/VisibilityType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/feed/contentcreation/Occasion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PhotoFrameType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileContent;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileContentUnion;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/ProfileLocalizedContent$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/forms/StartCelebrationPostParams;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/organization/Company;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/publishing/FirstPartyArticle;`, `Lcom/linkedin/android/pegasus/gen/voyager/identity/shared/MiniProfile;`, `Lcom/linkedin/android/profile/components/view/InlineVerificationComponentViewData;`, `Lcom/linkedin/android/profile/edit/shareableTrigger/ProfileFormShareableTriggerPreviewViewData;`, `Lcom/linkedin/android/profile/photo/edit/ProfilePhotoEditArgumentData;`, `Lcom/linkedin/android/sharing/framework/ShareMediaForCreateData;`. See the model inventory for field types.

<a id="bd9b21f1bf47ab42"></a>

## handlePostActionIfNeeded

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/toplevel/ProfileTopLevelPostActionPromoUtil;->handlePostActionIfNeeded(Lcom/linkedin/android/architecture/feature/FeatureViewModel;Lcom/linkedin/android/profile/toplevel/ProfileTopLevelPromoTriggerAction;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfilePromoTriggerAction;`. See the model inventory for field types.

<a id="c0805786f18c6b2b"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/toplevel/ViewModelTopCardModuleImpl$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/trust/verifications/VerificationEntryPoint;`, `Lcom/linkedin/android/profile/toplevel/ViewModelCoreModule$UrnTrigger;`, `Lcom/linkedin/android/profile/toplevel/topcard/ProfileTopCardData;`. See the model inventory for field types.

<a id="222c983b562744a9"></a>

## onDialogItemClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/toplevel/overflow/ProfileOverflowFragmentDash;->onDialogItemClick(I)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/tetris/ProfilePromoTriggerAction;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;`. See the model inventory for field types.

<a id="3b9cfde28a841689"></a>

## handleBlockNavigationResponse

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/toplevel/overflow/ProfileReportResponseObserver;->handleBlockNavigationResponse(Lcom/linkedin/android/infra/feature/NavigationResponse;)V
```


<a id="7009643ea091c27e"></a>

## fetchInvitationComposeViewData

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/profile/toplevel/topcard/ProfileConnectRequestNoteFeature;->fetchInvitationComposeViewData(Ljava/lang/String;)Landroidx/lifecycle/LiveData;
```


<a id="50d399b2ff1d9954"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/toplevel/topcard/ProfileFollowerInsightsFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/profile/toplevel/topcard/ProfileFollowerInsightsFragment;`. See the model inventory for field types.

<a id="0c553691db9dadcc"></a>

## onClick

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/toplevel/topcard/ProfileTopCardPresenter$1;->onClick(Landroid/view/View;)V
```

Central routes: `NOTIFICATION_EDGE_SETTING`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting$Builder;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSetting;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/notifications/edgesetting/EdgeSettingOptionType;`, `Lcom/linkedin/android/profile/toplevel/topcard/ProfileTopCardFeature;`. See the model inventory for field types.

<a id="41c4d33eb1c54c83"></a>

## onEvent

DEX: `classes6.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/profile/toplevel/topcard/ProfileTopCardStatefulActionSectionPresenter$2;->onEvent(Ljava/lang/Object;)Z
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/actions/ProfileActionType;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionResultViewData;`, `Lcom/linkedin/android/profile/components/actions/ProfileActionViewData;`, `Lcom/linkedin/android/profile/toplevel/topcard/ProfileTopCardStatefulActionSectionViewData;`. See the model inventory for field types.

<a id="1b2faf89d8af888e"></a>

## downloadDocument

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/treasury/SingleDocumentTreasuryFragment;->downloadDocument()V
```

Central routes: `MEDIA_ASSET_STATUS_V2`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/documentcontent/Document;`, `Lcom/linkedin/android/pegasus/gen/voyager/contentcreation/shared/MediaAssetStatus;`, `Lcom/linkedin/android/profile/treasury/SingleDocumentTreasuryFragment;`. See the model inventory for field types.

<a id="e53665938c598f08"></a>

## onBind

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/treasury/SingleDocumentTreasuryPresenter;->onBind(Lcom/linkedin/android/architecture/viewdata/ViewData;Landroidx/databinding/ViewDataBinding;)V
```


<a id="d24ab203bb3eeeab"></a>

## invoke

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/profile/treasury/TreasuryMediaFragment$$ExternalSyntheticLambda0;->invoke(Ljava/lang/Object;)Ljava/lang/Object;
```

Model declarations: `Lcom/linkedin/android/forms/FormElementViewData;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/InlineVerificationInputType;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PhotoFilterEditInfo;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/merged/gen/common/VectorImage;`, `Lcom/linkedin/android/profile/components/view/InlineVerificationComponentViewData;`, `Lcom/linkedin/android/profile/verification/ProfileVerificationViewData;`. See the model inventory for field types.

<a id="1b8f244d8a5b503d"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/treasury/TreasuryMediaFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```


<a id="eddcf22ac21ea893"></a>

## getC2paUrlSpan

DEX: `classes6.dex`. Return: `com.linkedin.android.infra.ui.spans.UrlSpan`.

```text
Lcom/linkedin/android/profile/utils/C2PAToolTipUtils;->getC2paUrlSpan()Lcom/linkedin/android/infra/ui/spans/UrlSpan;
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/help/linkedin/answer/a6282984`.

<a id="9e1ee9a2476e5acb"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/verification/ProfileVerificationFeature;-><init>(Landroid/os/Bundle;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;Ljava/lang/String;Lcom/linkedin/android/profile/verification/ProfileVerifiedInfoTransformer;Lcom/linkedin/android/profile/verification/ProfileVerificationRepository;)V
```


<a id="587d6ac883c34d72"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="680f69629d7f23af"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/profile/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="daae7014d7d60186"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/profile/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;[Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="e5009323cf2ea126"></a>

## internalGetViewDataBinding0$17

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/profile/view/DataBinderMapperImpl;->internalGetViewDataBinding0$17(Landroidx/databinding/DataBindingComponent;Landroid/view/View;ILjava/lang/Object;)Landroidx/databinding/ViewDataBinding;
```


<a id="e559e3d915cc0e3f"></a>

## executeBindings

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/profile/view/databinding/SingleDocumentTreasuryViewerFragmentBindingImpl;->executeBindings()V
```
