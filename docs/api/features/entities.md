# entities: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [buildCreateJobAlertRoute](#a2b72ea5a8ef1515) | arg0: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.JobAlertCreationChannel, arg1: com.linkedin.android.pegasus.dash.gen.voyager.dash.jobs.search.JobSearchQuery | JOBS_JOB_ALERTS |
| [getOpenToWorkFormElementInputRoute](#548da1bb350bcdee) | arg0: java.lang.String, arg1: boolean | OPEN_TO_WORK_FORM_ELEMENT_INPUT |
| [updateDashJobSeekerPreferencesRoute](#9040ae7a4e5c79d6) |  | JOBS_DASH_JOB_SEEKER_PREFERENCES |
| [onCreate](#d8d946e90ec85b92) | arg0: android.os.Bundle |  |
| [provideJobCacheStore](#2f736db55ae6a921) | arg0: com.linkedin.android.infra.data.FlagshipDataManager, arg1: com.linkedin.android.tracking.sensor.MetricsSensor, arg2: com.linkedin.android.careers.graphql.CareersGraphQLClient, arg3: com.linkedin.android.pem.PemTracker, arg4: com.linkedin.android.infra.tracking.PageInstanceRegistry |  |

<a id="a2b72ea5a8ef1515"></a>

## buildCreateJobAlertRoute

DEX: `classes3.dex`. Return: `android.net.Uri`.

```text
Lcom/linkedin/android/entities/CareersDashRouteUtils;->buildCreateJobAlertRoute(Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/JobAlertCreationChannel;Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/jobs/search/JobSearchQuery;)Landroid/net/Uri;
```

Central routes: `JOBS_JOB_ALERTS`.

<a id="548da1bb350bcdee"></a>

## getOpenToWorkFormElementInputRoute

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/entities/CareersDashRouteUtils;->getOpenToWorkFormElementInputRoute(Ljava/lang/String;Z)Ljava/lang/String;
```

Central routes: `OPEN_TO_WORK_FORM_ELEMENT_INPUT`.

<a id="9040ae7a4e5c79d6"></a>

## updateDashJobSeekerPreferencesRoute

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/entities/CareersDashRouteUtils;->updateDashJobSeekerPreferencesRoute()Ljava/lang/String;
```

Central routes: `JOBS_DASH_JOB_SEEKER_PREFERENCES`.

<a id="d8d946e90ec85b92"></a>

## onCreate

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/entities/job/controllers/JobActivity;->onCreate(Landroid/os/Bundle;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/launchpad/LaunchpadView;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.

<a id="2f736db55ae6a921"></a>

## provideJobCacheStore

DEX: `classes3.dex`. Return: `com.linkedin.android.careers.jobdetail.JobCacheStore`.

```text
Lcom/linkedin/android/entities/utils/EntitiesApplicationModule;->provideJobCacheStore(Lcom/linkedin/android/infra/data/FlagshipDataManager;Lcom/linkedin/android/tracking/sensor/MetricsSensor;Lcom/linkedin/android/careers/graphql/CareersGraphQLClient;Lcom/linkedin/android/pem/PemTracker;Lcom/linkedin/android/infra/tracking/PageInstanceRegistry;)Lcom/linkedin/android/careers/jobdetail/JobCacheStore;
```
