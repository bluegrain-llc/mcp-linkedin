# liauthlib: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [run](#240574e8ba5c4fa0) |  |  |
| [run](#185372e3f19ec5db) |  |  |
| [onResponse](#d1dcccdbea7a0857) | arg0: int, arg1: byte[], arg2: androidx.collection.ArrayMap, arg3: java.io.IOException |  |
| [run](#222fce9751467c1c) |  |  |
| [getRequestForPage](#d70b27a6d3120678) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | RELATIONSHIPS_DISCOVERY |
| [onResponse](#a3290a9a67d9f0a6) | arg0: int, arg1: byte[], arg2: androidx.collection.ArrayMap, arg3: java.io.IOException |  |
| [run](#29bfca1b1aa3f6c4) |  |  |
| [run](#c09be77341dd2cd4) |  |  |
| [getDataManagerRequest](#6bbc90bcf1d76659) |  | voyagerJobsDashJobPostingDetailSections.65c973ecf268b881b304305978de9fed |
| [onReceive](#0059db254b2c1d54) | arg0: android.content.Context, arg1: android.content.Intent |  |
| [<clinit>](#eef6b51de314ed18) |  |  |
| [<init>](#6998e68fd84ad975) | arg0: android.content.Context, arg1: com.linkedin.android.networking.interfaces.InternationalizationApi, arg2: boolean, arg3: java.util.concurrent.Executor, arg4: com.linkedin.android.growth.login.AuthLibTrackingEventListener, arg5: com.linkedin.android.infra.network.Auth$LiAuthLixCallback |  |
| [fetchProfileData](#98eac3d5cd5e2cb5) | arg0: java.lang.String, arg1: android.content.Context, arg2: java.lang.String, arg3: com.linkedin.android.infra.viewpool.ViewPoolHeater$$ExternalSyntheticLambda0 |  |
| [getLoginCookies](#5d2ba391d6c44224) | arg0: java.lang.String, arg1: com.linkedin.android.liauthlib.network.HttpOperationListener |  |
| [logoutInternal](#02944d35475b6b57) | arg0: android.content.Context, arg1: com.linkedin.android.liauthlib.common.LiAuthResponse$AuthListener, arg2: boolean, arg3: com.linkedin.android.liauthlib.LiAuth$LogoutReason |  |
| [setCustomHostname](#652f616897dc5500) | arg0: android.content.Context, arg1: java.lang.String |  |
| [setHost](#990329bb2c982582) | arg0: android.content.Context |  |
| [getInstance](#0363e46df9a3e47c) | arg0: android.content.Context, arg1: com.linkedin.android.infra.network.I18NManager, arg2: boolean, arg3: com.linkedin.android.growth.login.AuthLibTrackingEventListener, arg4: java.util.concurrent.Executor, arg5: com.linkedin.android.infra.network.Auth$LiAuthLixCallback |  |
| [shouldOverrideUrlLoading](#c827d50c56258e18) | arg0: android.webkit.WebView, arg1: java.lang.String |  |
| [onPermissionRequest](#0ab4da852eda4844) | arg0: android.webkit.PermissionRequest |  |
| [access$500](#94e39d88482b7091) | arg0: com.linkedin.android.liauthlib.LiAuthWebActivity, arg1: java.lang.String |  |
| [performRequestWithCSRFToken](#344aeb0d177343c9) | arg0: com.linkedin.android.liauthlib.network.HttpStack, arg1: java.lang.String, arg2: java.lang.Runnable, arg3: com.linkedin.android.liauthlib.common.LiCSRFResponse$CSRFListener |  |
| [addDefaultHeaders](#8f0df1080895a995) | arg0: java.util.Map |  |
| [performGET](#f22abe0e0e9b88e8) | arg0: java.lang.String, arg1: java.util.Map, arg2: com.linkedin.android.liauthlib.network.HttpOperationListener |  |
| [performGET](#35fe543efeebaa1b) | arg0: java.lang.String, arg1: java.util.Map, arg2: com.linkedin.android.liauthlib.network.HttpOperationListener, arg3: com.linkedin.android.liauthlib.network.PemRawResponseListener |  |
| [performPOST](#93df5cfd081ae368) | arg0: java.lang.String, arg1: java.util.Map, arg2: int, arg3: byte[], arg4: com.linkedin.android.liauthlib.network.HttpOperationListener |  |
| [performPOST](#131214275bf0eb36) | arg0: java.lang.String, arg1: java.util.Map, arg2: int, arg3: byte[], arg4: com.linkedin.android.liauthlib.network.HttpOperationListener, arg5: com.linkedin.android.liauthlib.network.PemRawResponseListener |  |
| [onPostLoginChallengeHeaderReceived](#fb85eb666624b36a) | arg0: java.lang.String |  |
| [access$dismiss](#4031f3d91fbabab9) | arg0: com.linkedin.android.liauthlib.postlogin.PostLoginChallengeWebViewActivity |  |
| [onCreate](#2559cd8c6d8bfcf5) | arg0: android.os.Bundle |  |
| [onPause](#8391d624c922ba37) |  |  |
| [addRequestHeaders](#8d94fce5e914389b) | arg0: android.content.Context, arg1: com.linkedin.android.liauthlib.network.HttpStack, arg2: java.lang.String, arg3: java.util.HashMap |  |
| [createAccount](#373f1b330bc3f2b4) | arg0: android.content.Context, arg1: com.linkedin.android.liauthlib.network.HttpStack, arg2: com.linkedin.android.liauthlib.registration.RegistrationInfo, arg3: boolean, arg4: com.linkedin.android.growth.registration.RegistrationLiveData, arg5: com.linkedin.android.liauthlib.LiAuthImpl$$ExternalSyntheticLambda22 |  |
| [access$000](#8e9750ea3ccd5d9d) | arg0: com.linkedin.android.networking.interfaces.RawResponse |  |
| [buildUrl](#e66540ada115d997) | arg0: java.lang.String |  |
| [onClick](#d1a15d7248257570) | arg0: android.view.View |  |
| [run](#62e12ab0466fef6e) |  |  |
| [onCreate](#de9b0a5d27d903a6) | arg0: android.os.Bundle |  |
| [getRequestHeaders](#2fe9f3b38af8d0c5) | arg0: android.content.Context, arg1: com.linkedin.android.liauthlib.network.HttpStack, arg2: java.lang.String |  |

<a id="240574e8ba5c4fa0"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda10;->run()V
```

Model declarations: `Lcom/linkedin/android/media/pages/mediaviewer/themes/MediaViewerThemePillViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/checkpoint/rm/associate`, `/checkpoint/rm/validate`.

<a id="185372e3f19ec5db"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda16;->run()V
```

Path/URL literals (presence does not prove endpoint use): `/uas/authenticate`.

<a id="d1dcccdbea7a0857"></a>

## onResponse

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda22;->onResponse(I[BLandroidx/collection/ArrayMap;Ljava/io/IOException;)V
```

Path/URL literals (presence does not prove endpoint use): `/checkpoint/challenges/emailVerificationChallenge/%s?displayTime=%d`, `/checkpoint/rm/associate`, `/checkpoint/rm/validate`, `/checkpoint/rm/validate-native-rm-cookie`, `/mob/sso/you`, `/signup/api/createAccount`.

<a id="222fce9751467c1c"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda26;->run()V
```

Path/URL literals (presence does not prove endpoint use): `/checkpoint/challenges/emailVerificationChallenge/`.

<a id="d70b27a6d3120678"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.GetRequestConfig`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda34;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/GetRequestConfig;
```

Central routes: `RELATIONSHIPS_DISCOVERY`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryCollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/discovery/DiscoveryEntity;`. See the model inventory for field types.

<a id="a3290a9a67d9f0a6"></a>

## onResponse

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda34;->onResponse(I[BLandroidx/collection/ArrayMap;Ljava/io/IOException;)V
```

Path/URL literals (presence does not prove endpoint use): `/uas/authenticate`.

<a id="29bfca1b1aa3f6c4"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda3;->run()V
```

Model declarations: `Lcom/linkedin/sdui/viewdata/action/ServerRequestActionViewData;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/checkpoint/pk/register`, `/checkpoint/rm/validate-native-rm-cookie`.

<a id="c09be77341dd2cd4"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda5;->run()V
```

Path/URL literals (presence does not prove endpoint use): `/checkpoint/pk/initiateLogin`, `/checkpoint/pk/initiateRegister`.

<a id="6bbc90bcf1d76659"></a>

## getDataManagerRequest

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda7;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `cardSectionTypes` | `field:Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda7;->f$1 Ljava/lang/Object;` | Unknown |
| `jobPostingUrn` | `toString(field:Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda7;->f$3 Ljava/lang/Object;)` | Unknown |
| `includeJobState` | `field:Ljava/lang/Boolean;->TRUE Ljava/lang/Boolean;` | Unknown |
| `jobUrl` | `register:v3` | Unknown |
| `trackingId` | `register:v4` | Unknown |

Persisted queries: `voyagerJobsDashJobPostingDetailSections.65c973ecf268b881b304305978de9fed`.
Response fields: `jobsDashJobPostingDetailSectionsByCardSectionTypes`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobPostingDetailSection;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="0059db254b2c1d54"></a>

## onReceive

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl$2;->onReceive(Landroid/content/Context;Landroid/content/Intent;)V
```

Path/URL literals (presence does not prove endpoint use): `/psettings/policy/accept`, `https://www.linkedin.com/legal/privacy-policy`.

<a id="eef6b51de314ed18"></a>

## <clinit>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl;-><clinit>()V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin-ei.cn`, `https://www.linkedin-ei.com`, `https://www.linkedin.cn`, `https://www.linkedin.com`.

<a id="6998e68fd84ad975"></a>

## <init>

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl;-><init>(Landroid/content/Context;Lcom/linkedin/android/networking/interfaces/InternationalizationApi;ZLjava/util/concurrent/Executor;Lcom/linkedin/android/growth/login/AuthLibTrackingEventListener;Lcom/linkedin/android/infra/network/Auth$LiAuthLixCallback;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="98eac3d5cd5e2cb5"></a>

## fetchProfileData

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl;->fetchProfileData(Ljava/lang/String;Landroid/content/Context;Ljava/lang/String;Lcom/linkedin/android/infra/viewpool/ViewPoolHeater$$ExternalSyntheticLambda0;)V
```

Path/URL literals (presence does not prove endpoint use): `/mob/sso/you`.

<a id="5d2ba391d6c44224"></a>

## getLoginCookies

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl;->getLoginCookies(Ljava/lang/String;Lcom/linkedin/android/liauthlib/network/HttpOperationListener;)V
```

Path/URL literals (presence does not prove endpoint use): `/uas/issueLoginCookie`.

<a id="02944d35475b6b57"></a>

## logoutInternal

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl;->logoutInternal(Landroid/content/Context;Lcom/linkedin/android/liauthlib/common/LiAuthResponse$AuthListener;ZLcom/linkedin/android/liauthlib/LiAuth$LogoutReason;)V
```

Path/URL literals (presence does not prove endpoint use): `/uas/directLogout`.

<a id="652f616897dc5500"></a>

## setCustomHostname

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl;->setCustomHostname(Landroid/content/Context;Ljava/lang/String;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin-ei.com`, `https://www.linkedin.com`.

<a id="990329bb2c982582"></a>

## setHost

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthImpl;->setHost(Landroid/content/Context;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin-ei.com`, `https://www.linkedin.com`.

<a id="0363e46df9a3e47c"></a>

## getInstance

DEX: `classes4.dex`. Return: `com.linkedin.android.liauthlib.LiAuthImpl`.

```text
Lcom/linkedin/android/liauthlib/LiAuthProvider;->getInstance(Landroid/content/Context;Lcom/linkedin/android/infra/network/I18NManager;ZLcom/linkedin/android/growth/login/AuthLibTrackingEventListener;Ljava/util/concurrent/Executor;Lcom/linkedin/android/infra/network/Auth$LiAuthLixCallback;)Lcom/linkedin/android/liauthlib/LiAuthImpl;
```


<a id="c827d50c56258e18"></a>

## shouldOverrideUrlLoading

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/liauthlib/LiAuthWebActivity$1;->shouldOverrideUrlLoading(Landroid/webkit/WebView;Ljava/lang/String;)Z
```

Path/URL literals (presence does not prove endpoint use): `/auth/authorize`, `/checkpoint/challenge/iframe?vcd=`, `/checkpoint/lg/login`.

<a id="0ab4da852eda4844"></a>

## onPermissionRequest

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/LiAuthWebActivity$2;->onPermissionRequest(Landroid/webkit/PermissionRequest;)V
```

Path/URL literals (presence does not prove endpoint use): `https://inquiry.withpersona.com/`, `https://withpersona.com/`.

<a id="94e39d88482b7091"></a>

## access$500

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/liauthlib/LiAuthWebActivity;->access$500(Lcom/linkedin/android/liauthlib/LiAuthWebActivity;Ljava/lang/String;)Z
```


<a id="344aeb0d177343c9"></a>

## performRequestWithCSRFToken

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/network/NetworkUtils;->performRequestWithCSRFToken(Lcom/linkedin/android/liauthlib/network/HttpStack;Ljava/lang/String;Ljava/lang/Runnable;Lcom/linkedin/android/liauthlib/common/LiCSRFResponse$CSRFListener;)V
```

Path/URL literals (presence does not prove endpoint use): `/uas/authenticate`.

<a id="8f0df1080895a995"></a>

## addDefaultHeaders

DEX: `classes4.dex`. Return: `java.util.Map`.

```text
Lcom/linkedin/android/liauthlib/network/impl/AuthHttpStackWrapper;->addDefaultHeaders(Ljava/util/Map;)Ljava/util/Map;
```


<a id="f22abe0e0e9b88e8"></a>

## performGET

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/network/impl/AuthHttpStackWrapper;->performGET(Ljava/lang/String;Ljava/util/Map;Lcom/linkedin/android/liauthlib/network/HttpOperationListener;)V
```


<a id="35fe543efeebaa1b"></a>

## performGET

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/network/impl/AuthHttpStackWrapper;->performGET(Ljava/lang/String;Ljava/util/Map;Lcom/linkedin/android/liauthlib/network/HttpOperationListener;Lcom/linkedin/android/liauthlib/network/PemRawResponseListener;)V
```


<a id="93df5cfd081ae368"></a>

## performPOST

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/network/impl/AuthHttpStackWrapper;->performPOST(Ljava/lang/String;Ljava/util/Map;I[BLcom/linkedin/android/liauthlib/network/HttpOperationListener;)V
```


<a id="131214275bf0eb36"></a>

## performPOST

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/network/impl/AuthHttpStackWrapper;->performPOST(Ljava/lang/String;Ljava/util/Map;I[BLcom/linkedin/android/liauthlib/network/HttpOperationListener;Lcom/linkedin/android/liauthlib/network/PemRawResponseListener;)V
```


<a id="fb85eb666624b36a"></a>

## onPostLoginChallengeHeaderReceived

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/postlogin/PostLoginChallengeHeaderListener;->onPostLoginChallengeHeaderReceived(Ljava/lang/String;)V
```


<a id="4031f3d91fbabab9"></a>

## access$dismiss

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/postlogin/PostLoginChallengeWebViewActivity;->access$dismiss(Lcom/linkedin/android/liauthlib/postlogin/PostLoginChallengeWebViewActivity;)V
```


<a id="2559cd8c6d8bfcf5"></a>

## onCreate

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/postlogin/PostLoginChallengeWebViewActivity;->onCreate(Landroid/os/Bundle;)V
```


<a id="8391d624c922ba37"></a>

## onPause

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/postlogin/PostLoginChallengeWebViewActivity;->onPause()V
```


<a id="8d94fce5e914389b"></a>

## addRequestHeaders

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/registration/RegistrationHelper;->addRequestHeaders(Landroid/content/Context;Lcom/linkedin/android/liauthlib/network/HttpStack;Ljava/lang/String;Ljava/util/HashMap;)V
```


<a id="373f1b330bc3f2b4"></a>

## createAccount

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/registration/RegistrationHelper;->createAccount(Landroid/content/Context;Lcom/linkedin/android/liauthlib/network/HttpStack;Lcom/linkedin/android/liauthlib/registration/RegistrationInfo;ZLcom/linkedin/android/growth/registration/RegistrationLiveData;Lcom/linkedin/android/liauthlib/LiAuthImpl$$ExternalSyntheticLambda22;)V
```


<a id="8e9750ea3ccd5d9d"></a>

## access$000

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;->access$000(Lcom/linkedin/android/networking/interfaces/RawResponse;)Ljava/lang/String;
```


<a id="e66540ada115d997"></a>

## buildUrl

DEX: `classes4.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;->buildUrl(Ljava/lang/String;)Ljava/lang/String;
```

Path/URL literals (presence does not prove endpoint use): `https://lix.corp.linkedin.com/api/external/tests?q=list&fields=testkey,fabric,variants&testkeyLike=`.

<a id="d1a15d7248257570"></a>

## onClick

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/thirdparty/LiThirdPartyAuthorizeActivity$1;->onClick(Landroid/view/View;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/legal/mobile/sony`, `https://www.linkedin.com/legal/pop/pop-privacy-policy`.

<a id="62e12ab0466fef6e"></a>

## run

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/thirdparty/LiThirdPartyAuthorizer$1;->run()V
```

Path/URL literals (presence does not prove endpoint use): `/uas/mobilesdk/authorize`.

<a id="de9b0a5d27d903a6"></a>

## onCreate

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/liauthlib/thirdparty/LiThirdPartyWebViewAuthorizeActivity;->onCreate(Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `/oauth/mobilesdk/authorization`, `https://www.linkedin.com`.

<a id="2fe9f3b38af8d0c5"></a>

## getRequestHeaders

DEX: `classes4.dex`. Return: `java.util.HashMap`.

```text
Lcom/linkedin/android/liauthlib/utils/LoginHelperUtil;->getRequestHeaders(Landroid/content/Context;Lcom/linkedin/android/liauthlib/network/HttpStack;Ljava/lang/String;)Ljava/util/HashMap;
```
