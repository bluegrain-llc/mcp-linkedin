#!/usr/bin/env python3
"""Index every packaged DEX definition and static network evidence, without running the app.

The method/field inventories are exhaustive for the input DEX files. API candidates and
linear register traces are evidence for investigation, not verified endpoint contracts.
"""

import argparse
import gc
import gzip
import hashlib
import json
import re
import sqlite3
import subprocess
import tempfile
import zipfile
from pathlib import Path

from androguard.core.dex import DEX
from loguru import logger

QUERY_ID = re.compile(r"^[A-Za-z][A-Za-z0-9_]+\.[0-9a-f]{32}$")
NETWORK_OWNER = re.compile(
    r"(?:/networking/(?:request|interfaces)/|/NetworkClient;|/LinkedInNetwork;|"
    r"/datamanager/|/graphqldatamanager/|/infra/graphql/|/restli/client/|"
    r"/grpc/(?:stub|MethodDescriptor)|/networking/grpc/|/infra/sdui/(?:network|repo)/)"
)
NETWORK_METHOD = re.compile(
    r"->(?:performGET|performPOST|getAbsoluteRequest|getRelativeRequest|setQueryId|"
    r"setQueryName|addVariable|setVariables|setResourcePath|setHttpMethod|setUserAgent|"
    r"buildRouteForId|buildUponRoot|newUrlRequestBuilder|asyncUnaryCall|blockingUnaryCall|"
    r"asyncServerStreamingCall|asyncBidiStreamingCall|newCall|setFullMethodName)\("
)
PROTOCOL_STRING = re.compile(
    r"^(?:https?://|/(?:voyager|uas|sdui|li|realtime|flagship|checkpoint|mobile|oauth)|"
    r"voyager[A-Z][A-Za-z0-9_/]*$|proto[./][A-Za-z0-9_./]+|[a-z][A-Za-z0-9_-]+/[A-Za-z][A-Za-z0-9_/?=-]*$)"
)
HEADER_STRING = re.compile(
    r"^(?:User-Agent|X-[A-Za-z0-9-]+|Csrf-Token|Accept(?:-[A-Za-z-]+)?|Content-Type|Authorization)$",
    re.IGNORECASE,
)
UA_METHOD = re.compile(
    r"->(?:setUserAgent|getDefaultUserAgent|getUserAgent|getUserAgentString|setUserAgentString)\("
)


def dump(value):
    return json.dumps(value, ensure_ascii=True, separators=(",", ":"))


def types(descriptor):
    return re.findall(r"\[*L[^;]+;|\[*[VZBSCIJFD]", descriptor.replace(" ", ""))


def readable_type(value):
    suffix = "[]" * (len(value) - len(value.lstrip("[")))
    value = value.lstrip("[")
    return (
        {
            "V": "void",
            "Z": "boolean",
            "B": "byte",
            "S": "short",
            "C": "char",
            "I": "int",
            "J": "long",
            "F": "float",
            "D": "double",
        }.get(value)
        or value.removeprefix("L").removesuffix(";").replace("/", ".")
    ) + suffix


def feature(owner):
    if owner.startswith("Lcom/linkedin/android/"):
        return owner.split("/")[3].split("$")[0].removesuffix(";")
    if owner.startswith("Lcom/linkedin/"):
        return owner.split("/")[2].split("$")[0].removesuffix(";")
    if owner.startswith("Lproto/"):
        return "protobuf"
    return "dependencies"


def own(owner):
    return owner.startswith(("Lcom/linkedin/", "Lproto/"))


def read_uleb(data, position):
    value, shift = 0, 0
    while True:
        byte = data[position]
        position += 1
        value |= (byte & 127) << shift
        if not byte & 128:
            return value, position
        shift += 7
        if shift > 35:
            raise ValueError("Invalid ULEB128")


def parameter_names(data, code, strings):
    if not code or not code.debug_info_off:
        return []
    position = code.debug_info_off
    _, position = read_uleb(data, position)
    count, position = read_uleb(data, position)
    result = []
    for _ in range(count):
        index, position = read_uleb(data, position)
        result.append(strings[index - 1] if index else None)
    return result


def value_text(value):
    if isinstance(value, dict):
        return str(value.get("expr", value.get("new", "unknown")))[:300]
    return str(value)[:300]


def field_reference(operands):
    return next((item[2] for item in operands if len(item) > 2 and item[0] == 258), None)


def method_analysis(method, data, strings, definitions):
    descriptor = method.get_descriptor().replace(" ", "")
    code = method.get_code()
    names = parameter_names(data, code, strings)
    params = types(descriptor.split(")", 1)[0])
    arguments = [
        {
            "name": names[i] if i < len(names) and names[i] else f"arg{i}",
            "jvm_type": t,
            "type": readable_type(t),
        }
        for i, t in enumerate(params)
    ]
    details = {
        "parameters": arguments,
        "return_type": readable_type(types(descriptor.split(")", 1)[1])[0]),
        "strings": [],
        "calls": [],
        "field_reads": [],
        "field_writes": [],
        "constructed_types": [],
        "http_methods": [],
        "trace_precision": "linear register trace; control-flow boundaries invalidate bindings",
    }
    if not code:
        return details, [], [], [], []
    registers, pending = {}, None
    register = code.get_registers_size() - code.get_ins_size()
    if not method.get_access_flags() & 8:
        registers[register] = {"expr": "this"}
        register += 1
    for arg in arguments:
        registers[register] = {"expr": f"parameter:{arg['name']}", "type": arg["type"]}
        register += 2 if arg["jvm_type"] in ("J", "D") else 1
    network_calls, references, route_assignments, ua_calls = [], [], [], []
    seen_strings, reads, constructed, methods_seen = set(), set(), set(), set()
    instructions = list(method.get_instructions_idx())
    boundaries = set()
    for offset, ins in instructions:
        for operand in ins.get_operands():
            if operand[0] == 3:
                boundaries.add(offset + operand[1] * 2)
    for offset, ins in instructions:
        if offset in boundaries:
            registers.clear()
        op = ins.get_name()
        operands = ins.get_operands()
        regs = [item[1] for item in operands if item[0] == 0]
        if op.startswith("const-string"):
            literal = next(item[2] for item in operands if len(item) > 2)
            registers[regs[0]] = literal
            seen_strings.add(literal)
        elif op.startswith("const-class"):
            literal = next(item[2] for item in operands if len(item) > 2)
            registers[regs[0]] = {"expr": f"class:{literal}"}
        elif op.startswith("const") and regs:
            registers[regs[0]] = next((item[1] for item in operands if item[0] == 1), None)
        elif op.startswith("new-instance"):
            literal = next(item[2] for item in operands if len(item) > 2)
            registers[regs[0]] = {"new": literal, "expr": f"new:{literal}"}
            constructed.add(literal)
        elif op.startswith("move-result") and regs:
            registers[regs[0]] = pending
        elif op.startswith("move") and len(regs) >= 2:
            registers[regs[0]] = registers.get(regs[1], {"expr": f"register:v{regs[1]}"})
        elif op.startswith(("sget", "iget")) and regs:
            ref = field_reference(operands)
            if ref:
                reads.add(ref)
                registers[regs[0]] = definitions.get(ref, {"expr": f"field:{ref}"})
        elif op.startswith("sput") and regs:
            ref = field_reference(operands)
            current = registers.get(regs[0])
            if ref and isinstance(current, (str, int, float)):
                definitions[ref] = current
                route_assignments.append((ref, current))
            elif ref and isinstance(current, dict) and current.get("enum_route"):
                route_assignments.append((ref, current["enum_route"]))
        elif op.startswith("iput") and regs:
            ref = field_reference(operands)
            if ref:
                details["field_writes"].append(
                    {
                        "offset": offset,
                        "field": ref,
                        "value": json.loads(
                            dump(registers.get(regs[0], {"expr": f"register:v{regs[0]}"}))
                        ),
                    }
                )
        elif op.startswith("invoke"):
            target = next((item[2] for item in operands if len(item) > 2 and item[0] == 256), None)
            if not target:
                continue
            references.append((target.replace(" ", ""), offset))
            vals = [registers.get(r, {"expr": f"register:v{r}"}) for r in regs]
            call = {"offset": offset, "target": target, "arguments": json.loads(dump(vals))}
            details["calls"].append(call)
            if NETWORK_OWNER.search(target) or NETWORK_METHOD.search(target):
                network_calls.append(call)
            if UA_METHOD.search(target):
                ua_calls.append(call)
            receiver = vals[0] if vals and not op.startswith("invoke-static") else None
            if "-><init>(" in target and isinstance(receiver, dict):
                receiver["constructor_arguments"] = json.loads(dump(vals[1:]))
                if "Routes;-><init>" in target and len(vals) >= 4 and isinstance(vals[3], str):
                    receiver["enum_route"] = vals[3]
                pending = None
            elif "Ljava/lang/StringBuilder;->append(" in target and isinstance(receiver, dict):
                receiver["expr"] = (value_text(receiver) + " + " + value_text(vals[-1]))[:400]
                pending = receiver
            elif re.search(
                r"->(?:appendPath|appendEncodedPath|appendQueryParameter|path|scheme|authority|addVariable|setQueryId|setQueryName|setFullMethodName)\(",
                target,
            ) and isinstance(receiver, dict):
                receiver["expr"] = (
                    value_text(receiver)
                    + "."
                    + target.split("->")[1].split("(")[0]
                    + "("
                    + ",".join(value_text(v) for v in vals[1:])
                    + ")"
                )[:400]
                pending = receiver
            else:
                expression = (
                    target.split("->")[-1].split("(")[0]
                    + "("
                    + ",".join(value_text(v) for v in vals)
                    + ")"
                )
                pending = {"expr": expression[:400], "result_of": target}
            verb = target.split("->")[-1].split("(")[0]
            if verb in ("performGET", "performPOST"):
                methods_seen.add(verb.removeprefix("perform"))
            elif verb == "setHttpMethod" and vals and isinstance(vals[-1], str):
                methods_seen.add(vals[-1])
        elif op.startswith(("if-", "goto", "packed-switch", "sparse-switch")):
            registers.clear()
            pending = None
        elif (
            regs
            and op != "check-cast"
            and op.startswith(
                (
                    "aget",
                    "array-length",
                    "instance-of",
                    "add-",
                    "sub-",
                    "mul-",
                    "div-",
                    "neg-",
                    "and-",
                    "or-",
                    "xor-",
                    "not-",
                    "int-to",
                    "long-to",
                )
            )
        ):
            # Do not leave stale constants after a register is overwritten.
            registers.pop(regs[0], None)
    details.update(
        strings=sorted(seen_strings),
        field_reads=sorted(reads),
        constructed_types=sorted(constructed),
        http_methods=sorted(methods_seen),
    )
    return details, network_calls, references, route_assignments, ua_calls


def initialize(db):
    db.executescript("""
    PRAGMA journal_mode=OFF; PRAGMA synchronous=OFF;
    CREATE TABLE artifacts(name TEXT PRIMARY KEY, sha256 TEXT, bytes INTEGER);
    CREATE TABLE dexfiles(apk TEXT, name TEXT, sha256 TEXT, bytes INTEGER, classes INTEGER, methods INTEGER, errors INTEGER);
    CREATE TABLE classes(signature TEXT PRIMARY KEY, dex TEXT, apk TEXT, parent TEXT, interfaces TEXT, access TEXT, feature TEXT, own INTEGER);
    CREATE TABLE methods(signature TEXT PRIMARY KEY, owner TEXT, name TEXT, descriptor TEXT, dex TEXT, apk TEXT, access TEXT, code_offset INTEGER, details TEXT, candidate INTEGER, own INTEGER);
    CREATE TABLE fields(signature TEXT PRIMARY KEY, owner TEXT, name TEXT, descriptor TEXT, access TEXT, initial_value TEXT);
    CREATE TABLE calls(caller TEXT, callee TEXT, offset INTEGER);
    CREATE TABLE network_calls(caller TEXT, offset INTEGER, target TEXT, arguments TEXT);
    CREATE TABLE literals(value TEXT, method TEXT, kind TEXT);
    CREATE TABLE assignments(field TEXT, value TEXT, method TEXT);
    CREATE TABLE user_agents(method TEXT, offset INTEGER, target TEXT, arguments TEXT);
    CREATE TABLE errors(apk TEXT, dex TEXT, method TEXT, error_type TEXT);
    CREATE TABLE native_libraries(apk TEXT, path TEXT, sha256 TEXT, bytes INTEGER, exports TEXT);
    """)


def export(db, output):
    output.mkdir(parents=True, exist_ok=True)
    counts = {}
    queries = {
        "methods": "SELECT m.signature,m.owner,m.name,m.descriptor,m.dex,m.apk,m.access,m.code_offset,m.own, json_extract(m.details,'$.parameters') AS parameters, json_extract(m.details,'$.return_type') AS return_type FROM methods m ORDER BY signature",
        "classes": "SELECT * FROM classes ORDER BY signature",
        "fields": "SELECT * FROM fields ORDER BY signature",
        "network-methods": "SELECT signature,owner,name,descriptor,dex,apk,access,details FROM methods WHERE candidate=1 ORDER BY owner,name,signature",
        "network-calls": "SELECT * FROM network_calls ORDER BY caller,offset",
        "user-agent-calls": "SELECT * FROM user_agents ORDER BY method,offset",
    }
    for filename, query in queries.items():
        count = 0
        with gzip.open(output / f"{filename}.jsonl.gz", "wt", encoding="utf-8") as stream:
            cursor = db.execute(query)
            keys = [item[0] for item in cursor.description]
            for row in cursor:
                value = dict(zip(keys, row, strict=True))
                for key in ("details", "arguments", "parameters", "interfaces", "initial_value"):
                    if isinstance(value.get(key), str):
                        value[key] = json.loads(value[key])
                stream.write(dump(value) + "\n")
                count += 1
        counts[filename] = count

    def records(query):
        cursor = db.execute(query)
        keys = [item[0] for item in cursor.description]
        return [dict(zip(keys, row, strict=True)) for row in cursor]

    summary = {
        "scope": "All declared DEX methods and fields in every supplied APK; network evidence is static and may include wrappers and false positives.",
        "artifacts": records("SELECT * FROM artifacts ORDER BY name"),
        "dex": records("SELECT * FROM dexfiles ORDER BY apk,name"),
        "counts": counts,
        "own_methods": db.execute("SELECT COUNT(*) FROM methods WHERE own=1").fetchone()[0],
        "native_methods": db.execute(
            "SELECT COUNT(*) FROM methods WHERE access LIKE '%native%'"
        ).fetchone()[0],
        "analysis_errors": records("SELECT * FROM errors"),
        "features": records(
            "SELECT c.feature,COUNT(DISTINCT c.signature) AS classes,COUNT(m.signature) AS methods,SUM(m.candidate) AS network_candidates FROM classes c JOIN methods m ON m.owner=c.signature WHERE c.own=1 GROUP BY c.feature ORDER BY c.feature"
        ),
        "native_libraries": records(
            "SELECT apk,path,sha256,bytes FROM native_libraries ORDER BY path"
        ),
        "limitations": [
            "A method inventory is not an endpoint inventory.",
            "Network candidates use request-builder call sites and protocol literals; not all are callable endpoints.",
            "Register traces are local, branch-sensitive evidence and do not substitute for interprocedural data-flow or runtime validation.",
            "DEX type declarations do not determine JSON field requiredness or server permissions.",
            "Native exported symbols do not recover stripped native implementations or dynamically loaded code.",
            "No authenticated LinkedIn requests are performed by this extractor.",
        ],
    }
    (output / "coverage.json").write_text(json.dumps(summary, indent=2) + "\n")
    (output / "native-exports.json").write_text(
        json.dumps(records("SELECT * FROM native_libraries ORDER BY path"), indent=2) + "\n"
    )
    for kind in ("query_id", "protocol"):
        values = records(
            f"SELECT value,group_concat(DISTINCT method) AS methods FROM literals WHERE kind='{kind}' GROUP BY value ORDER BY value"
        )
        for value in values:
            value["methods"] = value["methods"].split(",")
        (output / f"{kind.replace('_', '-')}-literals.json").write_text(
            json.dumps(values, indent=2) + "\n"
        )
    (output / "static-assignments.json").write_text(
        json.dumps(records("SELECT * FROM assignments ORDER BY field,method"), indent=2) + "\n"
    )
    print(
        dump({"exported": counts, "analysis_errors": len(summary["analysis_errors"])}), flush=True
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("apks", type=Path, nargs="+")
    parser.add_argument("--database", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.database.exists():
        parser.error(
            "Database exists; choose a new output path to preserve the previous extraction."
        )
    logger.remove()
    args.database.parent.mkdir(parents=True, exist_ok=True)
    db = sqlite3.connect(args.database)
    initialize(db)
    definitions = {}
    for apk in args.apks:
        blob = apk.read_bytes()
        db.execute(
            "INSERT INTO artifacts VALUES(?,?,?)",
            (apk.name, hashlib.sha256(blob).hexdigest(), len(blob)),
        )
        del blob
        with zipfile.ZipFile(apk) as archive:
            for entry in archive.namelist():
                if entry.endswith(".so"):
                    raw = archive.read(entry)
                    with tempfile.NamedTemporaryFile() as temporary:
                        temporary.write(raw)
                        temporary.flush()
                        completed = subprocess.run(
                            ["readelf", "--dyn-syms", "--wide", temporary.name],
                            capture_output=True,
                            text=True,
                            check=True,
                        )
                    symbols = []
                    for line in completed.stdout.splitlines():
                        parts = line.split()
                        if len(parts) >= 8 and parts[0].rstrip(":").isdigit() and parts[6] != "UND":
                            symbols.append(
                                {
                                    "name": parts[7],
                                    "type": parts[3],
                                    "binding": parts[4],
                                    "visibility": parts[5],
                                }
                            )
                    db.execute(
                        "INSERT INTO native_libraries VALUES(?,?,?,?,?)",
                        (apk.name, entry, hashlib.sha256(raw).hexdigest(), len(raw), dump(symbols)),
                    )
                    continue
                if not entry.endswith(".dex"):
                    continue
                print(dump({"scanning": apk.name + ":" + entry}), flush=True)
                data = archive.read(entry)
                dex = DEX(data)
                strings = dex.get_strings()
                classes = dex.get_classes()
                method_count, errors = 0, 0
                for cls in classes:
                    owner = cls.get_name()
                    db.execute(
                        "INSERT INTO classes VALUES(?,?,?,?,?,?,?,?)",
                        (
                            owner,
                            entry,
                            apk.name,
                            cls.get_superclassname(),
                            dump(cls.get_interfaces()),
                            cls.get_access_flags_string(),
                            feature(owner),
                            own(owner),
                        ),
                    )
                    for field in cls.get_fields():
                        ref = f"{owner}->{field.get_name()} {field.get_descriptor()}"
                        initial = field.get_init_value()
                        value = initial.get_value() if initial is not None else None
                        if not isinstance(value, (str, int, float, bool, type(None))):
                            value = str(value)
                        if value is not None:
                            definitions[ref] = value
                        db.execute(
                            "INSERT INTO fields VALUES(?,?,?,?,?,?)",
                            (
                                ref,
                                owner,
                                field.get_name(),
                                field.get_descriptor(),
                                field.get_access_flags_string(),
                                dump(value),
                            ),
                        )
                    for method in cls.get_methods():
                        method_count += 1
                        sig = f"{owner}->{method.get_name()}{method.get_descriptor().replace(' ', '')}"
                        try:
                            details, net, calls, assignments, ua = method_analysis(
                                method, data, strings, definitions
                            )
                        except Exception as error:  # noqa: BLE001 -- preserve inventory and report every failed method
                            errors += 1
                            db.execute(
                                "INSERT INTO errors VALUES(?,?,?,?)",
                                (apk.name, entry, sig, type(error).__name__),
                            )
                            details, net, calls, assignments, ua = {}, [], [], [], []
                        protocol = [
                            (value, "query_id" if QUERY_ID.fullmatch(value) else "protocol")
                            for value in details.get("strings", [])
                            if QUERY_ID.fullmatch(value) or PROTOCOL_STRING.search(value)
                        ]
                        candidate = bool(
                            own(owner)
                            and (
                                net
                                or protocol
                                or any(
                                    HEADER_STRING.fullmatch(value)
                                    for value in details.get("strings", [])
                                )
                                or any("Routes;->" in ref for ref in details.get("field_reads", []))
                            )
                        )
                        # Every definition is inventoried. Detailed evidence is retained for
                        # first-party API candidates and UA-setting call sites in any namespace.
                        stored = (
                            details
                            if candidate or ua
                            else {k: details.get(k) for k in ("parameters", "return_type")}
                        )
                        db.execute(
                            "INSERT INTO methods VALUES(?,?,?,?,?,?,?,?,?,?,?)",
                            (
                                sig,
                                owner,
                                method.get_name(),
                                method.get_descriptor().replace(" ", ""),
                                entry,
                                apk.name,
                                method.get_access_flags_string(),
                                method.get_code_off(),
                                dump(stored),
                                candidate,
                                own(owner),
                            ),
                        )
                        db.executemany(
                            "INSERT INTO calls VALUES(?,?,?)",
                            (
                                (sig, callee, offset)
                                for callee, offset in calls
                                if own(owner) or UA_METHOD.search(callee)
                            ),
                        )
                        db.executemany(
                            "INSERT INTO network_calls VALUES(?,?,?,?)",
                            (
                                (sig, c["offset"], c["target"], dump(c["arguments"]))
                                for c in net
                                if own(owner)
                            ),
                        )
                        db.executemany(
                            "INSERT INTO user_agents VALUES(?,?,?,?)",
                            ((sig, c["offset"], c["target"], dump(c["arguments"])) for c in ua),
                        )
                        db.executemany(
                            "INSERT INTO literals VALUES(?,?,?)",
                            ((value, sig, kind) for value, kind in protocol),
                        )
                        db.executemany(
                            "INSERT INTO assignments VALUES(?,?,?)",
                            ((ref, dump(value), sig) for ref, value in assignments),
                        )
                db.execute(
                    "INSERT INTO dexfiles VALUES(?,?,?,?,?,?,?)",
                    (
                        apk.name,
                        entry,
                        hashlib.sha256(data).hexdigest(),
                        len(data),
                        len(classes),
                        method_count,
                        errors,
                    ),
                )
                db.commit()
                print(
                    dump(
                        {
                            "completed": entry,
                            "classes": len(classes),
                            "methods": method_count,
                            "errors": errors,
                        }
                    ),
                    flush=True,
                )
                del classes, dex, strings, data
                cls = method = field = None
                gc.collect()
    db.executescript(
        "CREATE INDEX method_owner ON methods(owner); CREATE INDEX fields_owner ON fields(owner); CREATE INDEX calls_callee ON calls(callee); CREATE INDEX calls_caller ON calls(caller); CREATE INDEX literal_kind ON literals(kind); CREATE INDEX network_caller ON network_calls(caller);"
    )
    db.commit()
    export(db, args.output)
    db.close()


if __name__ == "__main__":
    main()
