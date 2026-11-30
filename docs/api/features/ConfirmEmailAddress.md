# ConfirmEmailAddress: extracted network methods

Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.

| Method | Parameters | Route / query |
| --- | --- | --- |
| [send](#5e3e70d6219ea898) | arg0: java.lang.String, arg1: java.lang.String, arg2: java.lang.String, arg3: com.linkedin.android.ConfirmEmailAddress.EmailManagementController$ResultListener, arg4: java.lang.String, arg5: boolean |  |
| [sendWorkEmailConfirmation](#15bdf0f5efed0419) | arg0: java.lang.String, arg1: com.linkedin.android.ConfirmEmailAddress.EmailManagementController$ResultListener |  |

<a id="5e3e70d6219ea898"></a>

## send

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/ConfirmEmailAddress/EmailManagementController;->send(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Lcom/linkedin/android/ConfirmEmailAddress/EmailManagementController$ResultListener;Ljava/lang/String;Z)V
```

Path/URL literals (presence does not prove endpoint use): `/psettings/email/emailConfirmationMessages`.

<a id="15bdf0f5efed0419"></a>

## sendWorkEmailConfirmation

DEX: `classes6.dex`. Return: `void`.

```text
Lcom/linkedin/android/ConfirmEmailAddress/EmailManagementController;->sendWorkEmailConfirmation(Ljava/lang/String;Lcom/linkedin/android/ConfirmEmailAddress/EmailManagementController$ResultListener;)V
```

Path/URL literals (presence does not prove endpoint use): `https://www.linkedin.com/psettings/email/workEmailConfirmationMessages`.
