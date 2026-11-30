# lieventobservability: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [invoke](#efc64b687e4b3819) |  |  |
| [executeRequestToTrackObserve](#f379dcdea2a80603) | arg0: com.linkedin.android.litrackinggrpc.generated.proto.com.linkedin.tracking.TrackObserveRequest |  |
| [drainBatches](#d10a17493b7cced8) |  |  |
| [drainMetrics](#7542035b8250a017) |  |  |

<a id="efc64b687e4b3819"></a>

## invoke

DEX: `classes7.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/lieventobservability/EventTelemetry$$ExternalSyntheticLambda0;->invoke()Ljava/lang/Object;
```


<a id="f379dcdea2a80603"></a>

## executeRequestToTrackObserve

DEX: `classes7.dex`. Return: `int`.

```text
Lcom/linkedin/lieventobservability/sync/TelemetryObserveNetworkSender;->executeRequestToTrackObserve(Lcom/linkedin/android/litrackinggrpc/generated/proto/com/linkedin/tracking/TrackObserveRequest;)I
```


<a id="d10a17493b7cced8"></a>

## drainBatches

DEX: `classes7.dex`. Return: `void`.

```text
Lcom/linkedin/lieventobservability/sync/TelemetryObserveRunner;->drainBatches()V
```


<a id="7542035b8250a017"></a>

## drainMetrics

DEX: `classes7.dex`. Return: `androidx.work.ListenableWorker$Result`.

```text
Lcom/linkedin/lieventobservability/sync/TelemetryObserveWorker;->drainMetrics()Landroidx/work/ListenableWorker$Result;
```
