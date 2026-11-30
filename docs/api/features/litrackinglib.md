# litrackinglib: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [access$1700](#291b786eb2a3715c) | arg0: com.linkedin.android.litrackinglib.media.tracking.MediaMeta |  |
| [createPageInstanceHeader](#4900a90a65ad2b9e) | arg0: com.linkedin.android.tracking.v2.event.PageInstance |  |
| [setUpAdsTracking](#e499a2fc373592b3) |  |  |
| [getPeriodicSyncEventQueueService](#1b687919846a18b3) |  |  |

<a id="291b786eb2a3715c"></a>

## access$1700

DEX: `classes.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/litrackinglib/media/tracking/MediaMeta;->access$1700(Lcom/linkedin/android/litrackinglib/media/tracking/MediaMeta;)Z
```


<a id="4900a90a65ad2b9e"></a>

## createPageInstanceHeader

DEX: `classes4.dex`. Return: `androidx.collection.ArrayMap`.

```text
Lcom/linkedin/android/litrackinglib/metric/Tracker;->createPageInstanceHeader(Lcom/linkedin/android/tracking/v2/event/PageInstance;)Landroidx/collection/ArrayMap;
```


<a id="e499a2fc373592b3"></a>

## setUpAdsTracking

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/litrackinglib/metric/Tracker;->setUpAdsTracking()V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/px/pushmaid`.

<a id="1b687919846a18b3"></a>

## getPeriodicSyncEventQueueService

DEX: `classes4.dex`. Return: `com.google.firebase.components.Component$Builder`.

```text
Lcom/linkedin/android/litrackinglib/network/MetricQueue;->getPeriodicSyncEventQueueService()Lcom/google/firebase/components/Component$Builder;
```

Path/URL literals (presence does not prove endpoint use): `http://localhost:8080/li/track`, `https://www.linkedin-ei.cn/li/track`, `https://www.linkedin-ei.com/li/track`, `https://www.linkedin-ei2.cn/li/track`, `https://www.linkedin-ei2.com/li/track`, `https://www.linkedin.cn/li/track`, `https://www.linkedin.com/li/track`.
