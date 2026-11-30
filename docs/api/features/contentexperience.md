# contentexperience: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<init>](#e4001bf5a2b6420b) | arg0: com.linkedin.android.contentexperience.ConsentInfoViewRepository, arg1: java.lang.String, arg2: com.linkedin.android.infra.data.FlagshipDataManager, arg3: int |  |
| [getDataManagerRequest](#e38f273fbfc6b178) |  | voyagerConsentexperienceDashAdConsentInfoView.1069827216dee5497b33955149e9fe3f, voyagerConsentexperienceDashAdConsentInfoView.afd715209ff59998d642bc4552c4a881, voyagerConsentexperienceDashAdConsentInfoView.e927447f34ca1ed57880fcbc6407f37e |

<a id="e4001bf5a2b6420b"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/contentexperience/ConsentInfoViewRepository$acceptAllAdsConsent$1;-><init>(Lcom/linkedin/android/contentexperience/ConsentInfoViewRepository;Ljava/lang/String;Lcom/linkedin/android/infra/data/FlagshipDataManager;I)V
```


<a id="e38f273fbfc6b178"></a>

## getDataManagerRequest

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/contentexperience/ConsentInfoViewRepository$acceptAllAdsConsent$1;->getDataManagerRequest()Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Persisted queries: `voyagerConsentexperienceDashAdConsentInfoView.1069827216dee5497b33955149e9fe3f`, `voyagerConsentexperienceDashAdConsentInfoView.afd715209ff59998d642bc4552c4a881`, `voyagerConsentexperienceDashAdConsentInfoView.e927447f34ca1ed57880fcbc6407f37e`.
Response fields: `doAcceptAllAdConsentsConsentexperienceDashAdConsentInfoView`, `doRejectAllAdConsentsConsentexperienceDashAdConsentInfoView`, `doTrackImpressionConsentexperienceDashAdConsentInfoView`.
Model declarations: `Lcom/linkedin/android/pegasus/gen/graphql/GraphQLResultResponseBuilder;`. See the model inventory for field types.
