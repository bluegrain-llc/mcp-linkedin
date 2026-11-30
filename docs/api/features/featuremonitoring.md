# featuremonitoring: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [cacheRequestEnqueued](#4f7f9eb22d8c64b6) | arg0: com.linkedin.android.datamanager.perf.DataRequestKey |  |
| [connectionDidTimeout](#80049310c1ee8a42) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [didReceiveFirstChunk](#7123c4495ef57dd6) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [dnsLookupDidEnd](#b30dde7881cdcc2f) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [dnsLookupWillStart](#24c9cfc3a0f73c17) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [generateRequestInfo](#82f99e340be2b837) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey |  |
| [networkRequestDidEnd](#2524d6f34e725855) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long, arg2: long, arg3: long, arg4: java.lang.String |  |
| [networkRequestDidEnd](#6033147d0c25aeab) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long, arg2: long, arg3: java.lang.String |  |
| [networkRequestEnqueued](#c393bbaa778dbc95) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey |  |
| [networkRequestWillStart](#a18e689836727434) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [populateInitialResourceInfo](#b9dc824a7962dd36) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: com.linkedin.android.tracer.resourceload.RequestInfo, arg2: boolean |  |
| [requestCancelled](#c45053ead67e6078) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey |  |
| [requestFailed](#93ce49088fb4ae37) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey |  |
| [requestSendingDidEnd](#9f19122bf7bc1499) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [requestSendingWillStart](#45c85f6d949ea3cd) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [requestSuccess](#ac6ebf6ff590e5ae) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey |  |
| [requestTimedOut](#29f46b0aa886bd2b) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey |  |
| [setCDNProvider](#a00caf99adbc0f05) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey |  |
| [setFabricId](#e6c0a6c3184efb35) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: java.lang.String |  |
| [setPopId](#c9bfb198c72563dd) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: java.lang.String |  |
| [setRequestType](#24a6be609b7a2f02) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: int |  |
| [setResponseHeaders](#6b06d12ea1e641a8) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: java.util.Map |  |
| [socketReuse](#875175c4c45a9af7) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: boolean |  |
| [sslHandshakeDidEnd](#20ecb7acedd0febe) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [sslHandshakeWillStart](#56714dd2c3a8c157) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [tcpConnectionDidEnd](#2da779f086540bea) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |
| [tcpConnectionWillStart](#141bdba0802b8f4e) | arg0: com.linkedin.android.datamanager.perf.NetworkRequestKey, arg1: long |  |

<a id="4f7f9eb22d8c64b6"></a>

## cacheRequestEnqueued

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->cacheRequestEnqueued(Lcom/linkedin/android/datamanager/perf/DataRequestKey;)V
```


<a id="80049310c1ee8a42"></a>

## connectionDidTimeout

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->connectionDidTimeout(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="7123c4495ef57dd6"></a>

## didReceiveFirstChunk

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->didReceiveFirstChunk(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="b30dde7881cdcc2f"></a>

## dnsLookupDidEnd

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->dnsLookupDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="24c9cfc3a0f73c17"></a>

## dnsLookupWillStart

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->dnsLookupWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="82f99e340be2b837"></a>

## generateRequestInfo

DEX: `classes.dex`. Return: `com.linkedin.android.tracer.resourceload.RequestInfo`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->generateRequestInfo(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;)Lcom/linkedin/android/tracer/resourceload/RequestInfo;
```


<a id="2524d6f34e725855"></a>

## networkRequestDidEnd

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->networkRequestDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;JJJLjava/lang/String;)V
```


<a id="6033147d0c25aeab"></a>

## networkRequestDidEnd

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->networkRequestDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;JJLjava/lang/String;)V
```


<a id="c393bbaa778dbc95"></a>

## networkRequestEnqueued

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->networkRequestEnqueued(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;)V
```


<a id="a18e689836727434"></a>

## networkRequestWillStart

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->networkRequestWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="b9dc824a7962dd36"></a>

## populateInitialResourceInfo

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->populateInitialResourceInfo(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;Lcom/linkedin/android/tracer/resourceload/RequestInfo;Z)V
```


<a id="c45053ead67e6078"></a>

## requestCancelled

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->requestCancelled(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;)V
```


<a id="93ce49088fb4ae37"></a>

## requestFailed

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->requestFailed(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;)V
```


<a id="9f19122bf7bc1499"></a>

## requestSendingDidEnd

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->requestSendingDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="45c85f6d949ea3cd"></a>

## requestSendingWillStart

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->requestSendingWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="ac6ebf6ff590e5ae"></a>

## requestSuccess

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->requestSuccess(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;)V
```


<a id="29f46b0aa886bd2b"></a>

## requestTimedOut

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->requestTimedOut(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;)V
```


<a id="a00caf99adbc0f05"></a>

## setCDNProvider

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->setCDNProvider(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;)V
```


<a id="e6c0a6c3184efb35"></a>

## setFabricId

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->setFabricId(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;Ljava/lang/String;)V
```


<a id="c9bfb198c72563dd"></a>

## setPopId

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->setPopId(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;Ljava/lang/String;)V
```


<a id="24a6be609b7a2f02"></a>

## setRequestType

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->setRequestType(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;I)V
```


<a id="6b06d12ea1e641a8"></a>

## setResponseHeaders

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->setResponseHeaders(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;Ljava/util/Map;)V
```


<a id="875175c4c45a9af7"></a>

## socketReuse

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->socketReuse(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;Z)V
```


<a id="20ecb7acedd0febe"></a>

## sslHandshakeDidEnd

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->sslHandshakeDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="56714dd2c3a8c157"></a>

## sslHandshakeWillStart

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->sslHandshakeWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="2da779f086540bea"></a>

## tcpConnectionDidEnd

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->tcpConnectionDidEnd(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```


<a id="141bdba0802b8f4e"></a>

## tcpConnectionWillStart

DEX: `classes.dex`. Return: `void`.

```text
Lcom/linkedin/android/featuremonitoring/tracer/TracerListener;->tcpConnectionWillStart(Lcom/linkedin/android/datamanager/perf/NetworkRequestKey;J)V
```
