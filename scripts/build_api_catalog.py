#!/usr/bin/env python3
"""Turn the complete DEX index into traceable API reference material and contracts."""

import argparse
import gzip
import hashlib
import json
import re
import sqlite3
from collections import defaultdict
from pathlib import Path

QUERY = re.compile(r"^[A-Za-z][A-Za-z0-9_]+\.[0-9a-f]{32}$")
ROUTE_FIELD = "Lcom/linkedin/android/infra/shared/Routes;->"


def text(value):
    if isinstance(value, dict):
        return value.get("expr", value.get("new", "unresolved"))
    return str(value)


def cell(value):
    return str(value).replace("|", "&#124;").replace("\n", " ").replace("`", "'")


def write_json(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, indent=2, ensure_ascii=True) + "\n")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--database", type=Path, required=True)
    parser.add_argument("--output", type=Path, default=Path("docs/api"))
    args = parser.parse_args()
    db = sqlite3.connect(f"file:{args.database}?mode=ro", uri=True)
    db.row_factory = sqlite3.Row
    output = args.output
    output.mkdir(parents=True, exist_ok=True)
    coverage = json.loads((output / "inventory/coverage.json").read_text())
    routes = {}
    for row in db.execute(
        "SELECT field,value,method FROM assignments WHERE field LIKE ?", (ROUTE_FIELD + "%",)
    ):
        name = row["field"].split("->")[1].split(" ")[0]
        value = json.loads(row["value"])
        if isinstance(value, str):
            routes[name] = {
                "name": name,
                "relative_path": value,
                "base_url": "https://www.linkedin.com/voyager/api/",
                "evidence": row["method"],
                "call_sites": [],
            }
    query_index = {
        row["value"]: {"query_id": row["value"], "variants": [], "constant_sources": []}
        for row in db.execute("SELECT DISTINCT value FROM literals WHERE kind='query_id'")
    }
    features = defaultdict(list)
    headers = []
    grpc = []
    for row in db.execute(
        "SELECT m.*,c.feature FROM methods m JOIN classes c ON c.signature=m.owner WHERE m.candidate=1 ORDER BY m.signature"
    ):
        details = json.loads(row["details"])
        method_id = hashlib.sha256(row["signature"].encode()).hexdigest()[:16]
        reads = details.get("field_reads", [])
        used_routes = []
        for ref in reads:
            if ref.startswith(ROUTE_FIELD):
                name = ref.split("->")[1].split(" ")[0]
                if name in routes:
                    routes[name]["call_sites"].append(method_id)
                    used_routes.append(name)
        strings = details.get("strings", [])
        ids = [s for s in strings if QUERY.fullmatch(s)]
        calls = details.get("calls", [])
        variables = []
        toplevel = []
        query_names = {}
        for call in calls:
            target = call["target"]
            values = call["arguments"]
            if (
                "Lcom/linkedin/graphql/client/Query;->setVariable(" in target
                and len(values) >= 3
                and isinstance(values[-1], str)
            ):
                variables.append(
                    {
                        "name": values[-1],
                        "binding": values[-2],
                        "requiredness": "not established",
                        "offset": call["offset"],
                    }
                )
            if "->withToplevelField(" in target and len(values) >= 2 and isinstance(values[1], str):
                toplevel.append(values[1])
            if "Lcom/linkedin/graphql/client/Query;" in target:
                literal_args = [value for value in values if isinstance(value, str)]
                for index, value in enumerate(literal_args[:-1]):
                    if QUERY.fullmatch(value) and not QUERY.fullmatch(literal_args[index + 1]):
                        query_names[value] = literal_args[index + 1]
            if "SduiGrpcRoutes;->route(" in target:
                literal_args = [v for v in values if isinstance(v, (str, int))]
                if len(literal_args) == 3:
                    grpc.append(
                        {
                            "rpc_method": literal_args[0],
                            "service": literal_args[1],
                            "server_streaming": bool(literal_args[2]),
                            "evidence": row["signature"],
                            "offset": call["offset"],
                        }
                    )
            if (
                any(key in target for key in ("->put(", "->setRequestProperty(", "->addHeader("))
                and len(values) >= 3
            ):
                key = values[-2]
                if isinstance(key, str) and re.fullmatch(
                    r"(?:X-[A-Za-z0-9-]+|User-Agent|Accept(?:-[A-Za-z-]+)?|Csrf-Token|Content-Type|Authorization)",
                    key,
                    re.IGNORECASE,
                ):
                    headers.append(
                        {
                            "name": key,
                            "value": values[-1],
                            "evidence": row["signature"],
                            "offset": call["offset"],
                        }
                    )
        mutation = any(
            "Lcom/linkedin/graphql/client/Query;->isMutation " in w["field"] and w["value"] == 1
            for w in details.get("field_writes", [])
        )
        operation_types = sorted(
            {
                w["value"]
                for w in details.get("field_writes", [])
                if "Lcom/linkedin/graphql/client/Query;->operationType " in w["field"]
                and isinstance(w["value"], str)
            }
        )
        model_refs = sorted(
            {
                ref.split("->")[0]
                for ref in reads
                if any(t in ref for t in ("/pegasus/", "Lproto/", "/generated/"))
            }
            | {
                value
                for value in details.get("constructed_types", [])
                if "/pegasus/" in value or value.startswith("Lproto/")
            }
        )
        entry = {
            "id": method_id,
            "signature": row["signature"],
            "owner": row["owner"],
            "name": row["name"],
            "dex": row["dex"],
            "parameters": details.get("parameters", []),
            "return_type": details.get("return_type"),
            "routes": used_routes,
            "query_ids": ids,
            "variables": variables,
            "response_fields": sorted(set(toplevel)),
            "model_types": model_refs,
            "http_methods_observed": details.get("http_methods", []),
            "protocol_literals": [
                s for s in strings if s.startswith(("/", "http://", "https://")) and len(s) <= 512
            ],
            "call_evidence": [
                c
                for c in calls
                if any(
                    k in c["target"]
                    for k in (
                        "Request",
                        "->setVariable(",
                        "->appendQueryParameter(",
                        "->performGET(",
                        "->performPOST(",
                        "Routes;",
                        "->setHttpMethod(",
                    )
                )
            ],
            "confidence": "static network candidate; does not establish a callable endpoint",
        }
        features[row["feature"]].append(entry)
        for query_id in ids:
            query_index[query_id]["constant_sources"].append(row["signature"])
            if query_id in query_names:
                query_index[query_id]["variants"].append(
                    {
                        "query_name": query_names[query_id],
                        "method": "POST" if mutation else "GET",
                        "transport_status": "ambiguous"
                        if mutation and len(ids) > 1
                        else "observed",
                        "variables_scope": "method-wide-candidates"
                        if len(ids) > 1
                        else "single-query-method",
                        "binding_limit": "Linear register evidence; requiredness and branch-specific assignments are not established. Repeated names are assignments to one map key, not repeated wire parameters.",
                        "operation_types": operation_types,
                        "variables": variables,
                        "response_fields": sorted(set(toplevel)),
                        "request_parameters": details.get("parameters", []),
                        "response_models": model_refs,
                        "evidence": row["signature"],
                        "method_id": method_id,
                        "live_verified": False,
                    }
                )
    for route in routes.values():
        route["call_sites"] = sorted(set(route["call_sites"]))
    for query in query_index.values():
        query["constant_sources"] = sorted(set(query["constant_sources"]))
    write_json(output / "routes.json", sorted(routes.values(), key=lambda value: value["name"]))
    write_json(
        output / "operations.json",
        sorted(query_index.values(), key=lambda value: value["query_id"]),
    )
    write_json(output / "header-observations.json", headers)
    write_json(output / "grpc-routes.json", grpc)
    links = []
    for name, entries in sorted(features.items()):
        safe = re.sub(r"[^A-Za-z0-9_-]", "_", name)
        write_json(output / "features" / f"{safe}.json", {"feature": name, "methods": entries})
        lines = [
            f"# {name}: extracted network methods",
            "",
            "Each entry is a static request-building candidate. JVM signatures and literal keys are exact; inferred argument traces can remain unresolved. No live compatibility is implied.",
            "",
            "| Method | Parameters | Route / query |",
            "| --- | --- | --- |",
        ]
        for entry in entries:
            params = ", ".join(f"{p['name']}: {p['type']}" for p in entry["parameters"])
            lines.append(
                f"| [{cell(entry['name'])}](#{entry['id']}) | {cell(params)} | {cell(', '.join(entry['routes'] + entry['query_ids']))} |"
            )
        for entry in entries:
            lines.extend(
                [
                    "",
                    f'<a id="{entry["id"]}"></a>',
                    "",
                    f"## {entry['name']}",
                    "",
                    f"DEX: `{entry['dex']}`. Return: `{entry['return_type']}`.",
                    "",
                    "```text",
                    entry["signature"],
                    "```",
                    "",
                ]
            )
            if entry["variables"]:
                lines.append(
                    "These are method-wide variable assignments. In merged/switch methods they can belong to different queries or branches; duplicates are repeated map assignments. Requiredness and per-branch membership remain unresolved."
                )
                lines.append("")
                lines.extend(["| Wire variable | Binding | Requiredness |", "| --- | --- | --- |"])
                for variable in entry["variables"]:
                    lines.append(
                        f"| `{cell(variable['name'])}` | `{cell(text(variable['binding']))}` | Unknown |"
                    )
                lines.append("")
            if entry["routes"]:
                lines.append(
                    "Central routes: " + ", ".join(f"`{name}`" for name in entry["routes"]) + "."
                )
            if entry["query_ids"]:
                lines.append(
                    "Persisted queries: "
                    + ", ".join(f"`{value}`" for value in entry["query_ids"])
                    + "."
                )
            if entry["response_fields"]:
                lines.append(
                    "Response fields: "
                    + ", ".join(f"`{value}`" for value in entry["response_fields"])
                    + "."
                )
            if entry["model_types"]:
                lines.append(
                    "Model declarations: "
                    + ", ".join(f"`{value}`" for value in entry["model_types"])
                    + ". See the model inventory for field types."
                )
            if entry["protocol_literals"]:
                lines.append(
                    "Path/URL literals (presence does not prove endpoint use): "
                    + ", ".join(f"`{cell(value)}`" for value in entry["protocol_literals"])
                    + "."
                )
        (output / "features" / f"{safe}.md").write_text("\n".join(lines).rstrip() + "\n")
        links.append(
            {
                "feature": name,
                "methods": len(entries),
                "reference": f"features/{safe}.md",
                "data": f"features/{safe}.json",
            }
        )
    # Model declarations preserve Java/protobuf metadata without inventing JSON schemas.
    model_count = 0
    with gzip.open(output / "inventory/models.jsonl.gz", "wt") as stream:
        for row in db.execute(
            "SELECT signature,parent FROM classes WHERE own=1 AND (signature LIKE '%/pegasus/%' OR signature LIKE 'Lproto/%' OR signature LIKE '%/generated/%') ORDER BY signature"
        ):
            fields = [
                dict(f)
                for f in db.execute(
                    "SELECT name,descriptor,access,initial_value FROM fields WHERE owner=? ORDER BY name",
                    (row["signature"],),
                )
            ]
            for value in fields:
                value["initial_value"] = json.loads(value["initial_value"])
            stream.write(
                json.dumps(
                    {
                        "type": row["signature"],
                        "parent": row["parent"],
                        "fields": fields,
                        "wire_requiredness": "not established from declarations",
                    },
                    separators=(",", ":"),
                )
                + "\n"
            )
            model_count += 1
    report = {
        "declared_methods": coverage["counts"]["methods"],
        "first_party_or_proto_methods": coverage["own_methods"],
        "network_candidates": sum(len(v) for v in features.values()),
        "central_routes": len(routes),
        "query_ids": len(query_index),
        "resolved_graphql_variants": sum(len(v["variants"]) for v in query_index.values()),
        "model_declarations": model_count,
        "header_assignments": len(headers),
        "grpc_routes": len(grpc),
        "feature_catalogs": links,
    }
    write_json(output / "catalog-summary.json", report)
    index = [
        "# Extracted API reference",
        "",
        "Start with [the client API specification](client-api-specification.md). This reference contains every statically identified network candidate, plus complete declared-method and model inventories. Candidates are not a claim that every backend operation has been recovered or tested.",
        "",
        "| Feature | Network candidates | Structured data |",
        "| --- | ---: | --- |",
    ]
    for link in links:
        index.append(
            f"| [{link['feature']}]({link['reference']}) | {link['methods']} | [JSON]({link['data']}) |"
        )
    index.extend(
        [
            "",
            "## Complete inventories",
            "",
            "- [Coverage, input hashes, per-DEX counts, limitations](inventory/coverage.json)",
            "- [All declared methods and parameter/return types](inventory/methods.jsonl.gz)",
            "- [All classes](inventory/classes.jsonl.gz)",
            "- [All declared fields](inventory/fields.jsonl.gz)",
            "- [Generated model declarations](inventory/models.jsonl.gz)",
            "- [Detailed network evidence](inventory/network-methods.jsonl.gz)",
            "- [Request-builder call sites](inventory/network-calls.jsonl.gz)",
            "- [User-agent call sites](inventory/user-agent-calls.jsonl.gz)",
            "- [Native library exports](inventory/native-exports.json)",
            "- [Persisted GraphQL IDs and resolved operation variants](operations.json)",
            "  Resolved ID/name pairs retain static method hints. Multi-query method bindings are candidates, not complete per-query schemas; `transport_status: ambiguous` must not be dispatched without further review.",
            "- [Central route constants and use sites](routes.json)",
            "- [Header assignments](header-observations.json)",
            "- [SDUI gRPC routes](grpc-routes.json)",
            "",
            "The gzip files contain one JSON record per line; they can be streamed without loading the whole app inventory into memory.",
        ]
    )
    (output / "README.md").write_text("\n".join(index) + "\n")
    print(json.dumps({key: value for key, value in report.items() if key != "feature_catalogs"}))


if __name__ == "__main__":
    main()
