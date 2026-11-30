# paymentslibrary: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [<clinit>](#57795cbd0443441b) |  |  |
| [getRequestForPage](#7a00d5684f902675) | arg0: int, arg1: int, arg2: com.linkedin.android.pegasus.gen.collection.CollectionTemplate | RELATIONSHIPS_DASH_INVITATION_ACCEPTANCE_NOTIFICATION_CARDS |

<a id="57795cbd0443441b"></a>

## <clinit>

DEX: `classes5.dex`. Return: `void`.

```text
Lcom/linkedin/android/paymentslibrary/gpb/GPBConstants;-><clinit>()V
```


<a id="7a00d5684f902675"></a>

## getRequestForPage

DEX: `classes5.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/paymentslibrary/gpb/lbp/GpbProductDetailsResource$$ExternalSyntheticLambda0;->getRequestForPage(IILcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```

Central routes: `RELATIONSHIPS_DASH_INVITATION_ACCEPTANCE_NOTIFICATION_CARDS`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationAcceptanceNotificationCard;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/relationships/invitation/InvitationAcceptanceNotificationsMetadata;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/pymk/AggregatedPymkCollectionMetadata;`, `Lcom/linkedin/android/pegasus/gen/voyager/relationships/shared/pymk/PeopleYouMayKnow;`. See the model inventory for field types.
