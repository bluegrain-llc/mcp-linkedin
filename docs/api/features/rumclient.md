# rumclient: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [run](#e2cee3e02d7c7a71) |  |  |
| [queueIdle](#c64f77857e71e4cc) |  |  |
| [onApplicationDidEnterBackground](#05068ffd3b8f7b47) |  |  |
| [onApplicationDidEnterForeground](#4f62899e9533d64b) |  |  |
| [setHttpResponseHeaders](#64bf6d079460921a) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.util.Map |  |
| [<clinit>](#74d7c25781fd8fcd) |  |  |

<a id="e2cee3e02d7c7a71"></a>

## run

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/rumclient/CedexisRUM$$ExternalSyntheticLambda0;->run()V
```

Path/URL literals (presence does not prove endpoint use): `https://radar.cedexis.com/0/0/radar.html`.

<a id="c64f77857e71e4cc"></a>

## queueIdle

DEX: `classes4.dex`. Return: `boolean`.

```text
Lcom/linkedin/android/rumclient/PulsarRUM$$ExternalSyntheticLambda1;->queueIdle()Z
```

Path/URL literals (presence does not prove endpoint use): `https://cs.ns1p.net/u.html?a=1516sqc`.

<a id="05068ffd3b8f7b47"></a>

## onApplicationDidEnterBackground

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/rumclient/RUMClient$1;->onApplicationDidEnterBackground()V
```


<a id="4f62899e9533d64b"></a>

## onApplicationDidEnterForeground

DEX: `classes4.dex`. Return: `void`.

```text
Lcom/linkedin/android/rumclient/RUMClient$1;->onApplicationDidEnterForeground()V
```


<a id="64bf6d079460921a"></a>

## setHttpResponseHeaders

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/rumclient/RUMClient;->setHttpResponseHeaders(Ljava/lang/String;Ljava/lang/String;Ljava/util/Map;)V
```


<a id="74d7c25781fd8fcd"></a>

## <clinit>

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/rumclient/RUMResponseHeaderUtil;-><clinit>()V
```
