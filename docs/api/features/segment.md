# segment: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [fetchAsync](#906d2c588fd80a05) | arg0: boolean, arg1: com.linkedin.android.segment.ChameleonConfigFetcher$ConfigFetchCallback | LAUNCH_ALERT |

<a id="906d2c588fd80a05"></a>

## fetchAsync

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/segment/ChameleonConfigFetcher;->fetchAsync(ZLcom/linkedin/android/segment/ChameleonConfigFetcher$ConfigFetchCallback;)V
```

Central routes: `LAUNCH_ALERT`.
Model declarations: `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/segments/chameleon/ChameleonConfigItem;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`, `Lcom/linkedin/android/pegasus/gen/voyager/common/CollectionMetadata;`. See the model inventory for field types.
Path/URL literals (presence does not prove endpoint use): `/voyager/api/`.
