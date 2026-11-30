# libra: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [onLoadWithArgument](#4d7296b006a55d4b) | arg0: java.lang.Object | voyagerPremiumDashLibraCard.91caae7338113a67cff9493df82ef0b7, voyagerPremiumDashLibraExport.400bad221423aa3cbcf5bcec4fd57c0a |

<a id="4d7296b006a55d4b"></a>

## onLoadWithArgument

DEX: `classes4.dex`. Return: `androidx.lifecycle.LiveData`.

```text
Lcom/linkedin/android/libra/LibraFeatureImpl$_libraViewLiveData$1;->onLoadWithArgument(Ljava/lang/Object;)Landroidx/lifecycle/LiveData;
```

These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved.

| Wire variable | Binding | Requiredness |
| --- | --- | --- |
| `libraCardUrn` | `register:v9` | Unknown |
| `product` | `field:Lcom/linkedin/android/libra/LibraRequestContext;->product Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/LibraProduct;` | Unknown |
| `targetEntityUrn` | `valueOf(field:Lcom/linkedin/android/libra/LibraRequestContext;->targetEntityUrn Lcom/linkedin/android/pegasus/gen/common/Urn;)` | Unknown |

Persisted queries: `voyagerPremiumDashLibraCard.91caae7338113a67cff9493df82ef0b7`, `voyagerPremiumDashLibraExport.400bad221423aa3cbcf5bcec4fd57c0a`.
Response fields: `premiumDashLibraCardById`, `premiumDashLibraExportByTargetEntity`.
Model declarations: `Lcom/linkedin/android/libra/LibraFeatureImpl$LibraCardInputArguments;`, `Lcom/linkedin/android/libra/LibraRequestContext;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/LibraExportDetails;`, `Lcom/linkedin/android/pegasus/dash/gen/voyager/dash/libra/card/LibraCard;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplate;`, `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.
