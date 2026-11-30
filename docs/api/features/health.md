# health: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [trackFeatureDegradations](#cc962100f5812e00) | arg0: java.util.Set, arg1: java.lang.String, arg2: java.lang.String, arg3: java.util.Map, arg4: java.lang.Integer, arg5: com.linkedin.gen.avro2pegasus.events.common.pem.ResponseErrorTypeV2, arg6: java.lang.Throwable, arg7: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [classifyResponseErrorTypeAndRefineBasedOnHeaders](#75896f15dabd14b4) | arg0: com.linkedin.android.networking.NetworkRequestException |  |

<a id="cc962100f5812e00"></a>

## trackFeatureDegradations

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/health/pem/PemAvailabilityReporterImpl;->trackFeatureDegradations(Ljava/util/Set;Ljava/lang/String;Ljava/lang/String;Ljava/util/Map;Ljava/lang/Integer;Lcom/linkedin/gen/avro2pegasus/events/common/pem/ResponseErrorTypeV2;Ljava/lang/Throwable;Lcom/linkedin/android/tracking/v2/event/PageInstance;)V
```


<a id="75896f15dabd14b4"></a>

## classifyResponseErrorTypeAndRefineBasedOnHeaders

DEX: `classes3.dex`. Return: `com.linkedin.gen.avro2pegasus.events.common.pem.ResponseErrorTypeV2`.

```text
Lcom/linkedin/android/health/pem/PemDegradationEventUtil;->classifyResponseErrorTypeAndRefineBasedOnHeaders(Lcom/linkedin/android/networking/NetworkRequestException;)Lcom/linkedin/gen/avro2pegasus/events/common/pem/ResponseErrorTypeV2;
```
