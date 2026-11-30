# graphqldatamanager: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [discardResponseStream](#b7e005425e3649be) |  |  |
| [<init>](#596ae07fa033abe9) | arg0: com.linkedin.android.graphqldatamanager.GraphQLErrorPayload, arg1: java.io.ByteArrayInputStream, arg2: java.util.HashMap, arg3: java.lang.Integer |  |
| [coerceToCustomType](#37eddff7ccad9be8) | arg0: com.linkedin.data.lite.DataReader |  |
| [coerceToCustomType](#105434808bd7241c) | arg0: java.lang.Object |  |
| [coerceToCustomType](#a10790fc66f1fd80) | arg0: java.util.Map |  |
| [toDataManagerException](#f83608af116a78d8) |  |  |
| [build](#1d05d31629608527) |  |  |
| [fillInQueryParams](#681585e1645afc5f) |  |  |
| [<init>](#867b4d33827cd309) | arg0: int, arg1: com.linkedin.graphql.client.Query |  |
| [attachReactiveParseListener](#822f7ce4fb72985d) | arg0: boolean, arg1: com.linkedin.android.liauthlib.sso.LiSSOHelper$1 |  |
| [build](#fdb07fb66c3ded4f) |  |  |
| [getUrl](#3fb14517e7204ba2) |  |  |
| [requestType](#29267eb8806331e1) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [requestType](#c67142c11933f0c1) | arg0: com.linkedin.android.datamanager.resources.DataManagerRequestType |  |
| [trackingSessionId](#75b89727e9e58c3d) | arg0: java.lang.String |  |
| [trackingSessionId](#ac6edd0c452b82a5) | arg0: java.lang.String |  |
| [withToplevelArrayField](#9d73de9734ef0226) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder |  |
| [withToplevelField](#85f555682506cc46) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder |  |
| [build](#59e1b3b88e130fc0) | arg0: com.linkedin.data.lite.RecordTemplate$Flavor |  |
| [accept](#1ce3e5bcb51b3858) | arg0: com.linkedin.data.lite.DataProcessor |  |
| [findError](#4e350852f6773fb3) | arg0: java.lang.Integer, arg1: java.lang.String |  |
| [getData](#6bdd4b95c73e9665) |  |  |
| [getError](#ee775f60c3c41568) |  |  |
| [getErrors](#8bd6abcd8780d01d) |  |  |
| [build](#9273d5a9823fc543) | arg0: com.linkedin.data.lite.DataReader |  |
| [withToplevelField](#94fd477c378f1a74) | arg0: java.lang.String, arg1: com.linkedin.data.lite.DataTemplateBuilder |  |
| [createErrorResource](#88abb7146a9c5ab0) | arg0: com.linkedin.android.architecture.data.Resource |  |

<a id="b7e005425e3649be"></a>

## discardResponseStream

DEX: `classes8.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLDataManagerException$1;->discardResponseStream()V
```


<a id="596ae07fa033abe9"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLDataManagerException;-><init>(Lcom/linkedin/android/graphqldatamanager/GraphQLErrorPayload;Ljava/io/ByteArrayInputStream;Ljava/util/HashMap;Ljava/lang/Integer;)V
```


<a id="37eddff7ccad9be8"></a>

## coerceToCustomType

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLErrorCoercer;->coerceToCustomType(Lcom/linkedin/data/lite/DataReader;)Ljava/lang/Object;
```


<a id="105434808bd7241c"></a>

## coerceToCustomType

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLErrorCoercer;->coerceToCustomType(Ljava/lang/Object;)Ljava/lang/Object;
```


<a id="a10790fc66f1fd80"></a>

## coerceToCustomType

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLErrorPayload`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLErrorCoercer;->coerceToCustomType(Ljava/util/Map;)Lcom/linkedin/android/graphqldatamanager/GraphQLErrorPayload;
```


<a id="f83608af116a78d8"></a>

## toDataManagerException

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLDataManagerException`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLErrorPayload;->toDataManagerException()Lcom/linkedin/android/graphqldatamanager/GraphQLDataManagerException;
```


<a id="1d05d31629608527"></a>

## build

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLQueryRequestBuilder;->build()Lcom/linkedin/android/datamanager/DataRequest;
```


<a id="681585e1645afc5f"></a>

## fillInQueryParams

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLQueryRequestBuilder;->fillInQueryParams()V
```


<a id="867b4d33827cd309"></a>

## <init>

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;-><init>(ILcom/linkedin/graphql/client/Query;)V
```


<a id="822f7ce4fb72985d"></a>

## attachReactiveParseListener

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->attachReactiveParseListener(ZLcom/linkedin/android/liauthlib/sso/LiSSOHelper$1;)V
```

Model declarations: `Lcom/linkedin/android/pegasus/gen/collection/CollectionTemplateBuilder;`. See the model inventory for field types.

<a id="fdb07fb66c3ded4f"></a>

## build

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->build()Lcom/linkedin/android/datamanager/DataRequest;
```


<a id="3fb14517e7204ba2"></a>

## getUrl

DEX: `classes3.dex`. Return: `java.lang.String`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->getUrl()Ljava/lang/String;
```


<a id="29267eb8806331e1"></a>

## requestType

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->requestType(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="c67142c11933f0c1"></a>

## requestType

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->requestType(Lcom/linkedin/android/datamanager/resources/DataManagerRequestType;)V
```


<a id="75b89727e9e58c3d"></a>

## trackingSessionId

DEX: `classes3.dex`. Return: `com.linkedin.android.datamanager.DataRequest$Builder`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->trackingSessionId(Ljava/lang/String;)Lcom/linkedin/android/datamanager/DataRequest$Builder;
```


<a id="ac6edd0c452b82a5"></a>

## trackingSessionId

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->trackingSessionId(Ljava/lang/String;)V
```


<a id="9d73de9734ef0226"></a>

## withToplevelArrayField

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->withToplevelArrayField(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;)V
```


<a id="85f555682506cc46"></a>

## withToplevelField

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLRequestBuilder;->withToplevelField(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;)V
```


<a id="59e1b3b88e130fc0"></a>

## build

DEX: `classes3.dex`. Return: `com.linkedin.data.lite.RecordTemplate`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLResponse$Builder;->build(Lcom/linkedin/data/lite/RecordTemplate$Flavor;)Lcom/linkedin/data/lite/RecordTemplate;
```


<a id="1ce3e5bcb51b3858"></a>

## accept

DEX: `classes3.dex`. Return: `com.linkedin.data.lite.DataTemplate`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLResponse;->accept(Lcom/linkedin/data/lite/DataProcessor;)Lcom/linkedin/data/lite/DataTemplate;
```


<a id="4e350852f6773fb3"></a>

## findError

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLErrorPayload`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLResponse;->findError(Ljava/lang/Integer;Ljava/lang/String;)Lcom/linkedin/android/graphqldatamanager/GraphQLErrorPayload;
```


<a id="6bdd4b95c73e9665"></a>

## getData

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLResponse;->getData()Ljava/lang/Object;
```


<a id="ee775f60c3c41568"></a>

## getError

DEX: `classes3.dex`. Return: `com.linkedin.android.graphqldatamanager.GraphQLErrorPayload`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLResponse;->getError()Lcom/linkedin/android/graphqldatamanager/GraphQLErrorPayload;
```


<a id="8bd6abcd8780d01d"></a>

## getErrors

DEX: `classes3.dex`. Return: `java.util.ArrayList`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLResponse;->getErrors()Ljava/util/ArrayList;
```


<a id="9273d5a9823fc543"></a>

## build

DEX: `classes3.dex`. Return: `java.lang.Object`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLResponseBuilder;->build(Lcom/linkedin/data/lite/DataReader;)Ljava/lang/Object;
```


<a id="94fd477c378f1a74"></a>

## withToplevelField

DEX: `classes3.dex`. Return: `void`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLResponseBuilder;->withToplevelField(Ljava/lang/String;Lcom/linkedin/data/lite/DataTemplateBuilder;)V
```


<a id="88abb7146a9c5ab0"></a>

## createErrorResource

DEX: `classes3.dex`. Return: `com.linkedin.android.architecture.data.Resource$Error`.

```text
Lcom/linkedin/android/graphqldatamanager/GraphQLTransformations;->createErrorResource(Lcom/linkedin/android/architecture/data/Resource;)Lcom/linkedin/android/architecture/data/Resource$Error;
```
