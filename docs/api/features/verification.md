# verification: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onResume](#c195eff1bb0aaa12) |  |  |
| [neptuneTrustVerification](#38cc827597de32d7) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: java.lang.String, arg4: java.lang.String, arg5: java.lang.String, arg6: java.lang.String |  |
| [access$verifyLivenessCheckFragmentRuntime](#849b1f0a7e022543) | arg0: com.linkedin.android.verification.digilocker.DigilockerLivenessCheckPresenter, arg1: androidx.fragment.app.Fragment, arg2: com.linkedin.android.verification.digilocker.DigilockerLivenessCheckFeature, arg3: android.app.Application, arg4: kotlin.coroutines.jvm.internal.ContinuationImpl |  |
| [onViewCreated](#5ee445d20a8fc6a1) | arg0: android.view.View, arg1: android.os.Bundle |  |
| [<clinit>](#367765e8dd4b8f5c) |  | voyagerTrustDashVerificationEntryPointPages.cf2e745bebd5f452a075ced2c7033f32 |
| [<init>](#89fa09da17f6df1d) |  |  |
| [apply](#853838ded2f5aac3) | arg0: com.linkedin.android.verification.takeover.IdentityVerificationTakeoverTransformer$Input |  |
| [<clinit>](#15df4e19ad326e20) |  |  |
| [getDataBinder](#a6521e64cd03f784) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |
| [<clinit>](#305439917c578598) |  |  |
| [getDataBinder](#65bc049a82c05fd0) | arg0: androidx.databinding.DataBindingComponent, arg1: android.view.View, arg2: int |  |

<a id="c195eff1bb0aaa12"></a>

## onResume

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/verification/CustomTabLauncherActivity;->onResume()V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com`.

<a id="38cc827597de32d7"></a>

## neptuneTrustVerification

DEX: `classes6.dex`. Return: `android.content.Intent`.

```text
Lcom/linkedin/android/verification/VerificationUrlMappingImpl;->neptuneTrustVerification(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Landroid/content/Intent;
```

Path/URL literals (presence does not prove endpoint use): `https://`.

<a id="849b1f0a7e022543"></a>

## access$verifyLivenessCheckFragmentRuntime

DEX: `classes6.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/verification/digilocker/DigilockerLivenessCheckPresenter;->access$verifyLivenessCheckFragmentRuntime(Lcom/linkedin/android/verification/digilocker/DigilockerLivenessCheckPresenter;Landroidx/fragment/app/Fragment;Lcom/linkedin/android/verification/digilocker/DigilockerLivenessCheckFeature;Landroid/app/Application;Lkotlin/coroutines/jvm/internal/ContinuationImpl;)Ljava/lang/Object;
```

Path/URL literals (presence does not prove endpoint use): `https://dev-settings.invalid/dfm-verification`.

<a id="5ee445d20a8fc6a1"></a>

## onViewCreated

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/verification/entra/EntraVerificationPromptScreenFragment;->onViewCreated(Landroid/view/View;Landroid/os/Bundle;)V
```

Path/URL literals (presence does not prove endpoint use): `https://myaccountlinkedinpilot.azurewebsites.net`.

<a id="367765e8dd4b8f5c"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/verification/graphql/VerificationGraphQLClient;-><clinit>()V
```

Persisted queries: `voyagerTrustDashVerificationEntryPointPages.cf2e745bebd5f452a075ced2c7033f32`.

<a id="89fa09da17f6df1d"></a>

## <init>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/verification/graphql/VerificationGraphQLClient;-><init>()V
```


<a id="853838ded2f5aac3"></a>

## apply

DEX: `classes6.dex`. Return: `com.linkedin.android.verification.takeover.IdentityVerificationTakeoverViewData`.

```text
Lcom/linkedin/android/verification/takeover/IdentityVerificationTakeoverTransformer;->apply(Lcom/linkedin/android/verification/takeover/IdentityVerificationTakeoverTransformer$Input;)Lcom/linkedin/android/verification/takeover/IdentityVerificationTakeoverViewData;
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/ImageReference;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/common/text/TextViewModel;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/PhotoFilterPicture;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/identity/profile/Profile;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadCta;`, `Lcom/linkedin/android/verification/takeover/IdentityVerificationTakeoverTransformer$Input;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/trust/verification?isSelfView=false&isDeeplinkToCCT=true`, `https://www.linkedin.com/verify?entryPoint=TAKEOVER_SCREEN`.

<a id="15df4e19ad326e20"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/verification/view/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="a6521e64cd03f784"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/verification/view/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```


<a id="305439917c578598"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/verification/view/api/DataBinderMapperImpl$InnerLayoutIdLookup;-><clinit>()V
```


<a id="65bc049a82c05fd0"></a>

## getDataBinder

DEX: `classes6.dex`. Return: `androidx.databinding.ViewDataBinding`.

```text
Lcom/linkedin/android/verification/view/api/DataBinderMapperImpl;->getDataBinder(Landroidx/databinding/DataBindingComponent;Landroid/view/View;I)Landroidx/databinding/ViewDataBinding;
```
