#!/usr/bin/env python3
"""Record APK identity/signers and an evidence index; never execute the APK."""

import argparse
import hashlib
import json
import re
import subprocess
from pathlib import Path

from androguard.core.apk import APK
from loguru import logger


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("apk", type=Path)
    parser.add_argument("--decompiled", type=Path)
    parser.add_argument(
        "--apksigner-jar", type=Path, help="Official Android build-tools apksigner.jar"
    )
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    signature = {"performed": False}
    if args.apksigner_jar:
        verified = subprocess.run(
            [
                "java",
                "-Xmx256m",
                "-jar",
                str(args.apksigner_jar),
                "verify",
                "--verbose",
                "--print-certs",
                str(args.apk),
            ],
            capture_output=True,
            text=True,
            timeout=120,
            check=True,
        )
        signature = {
            "performed": True,
            "passed": True,
            "apksigner_jar_sha256": hashlib.sha256(args.apksigner_jar.read_bytes()).hexdigest(),
            "verified_schemes": re.findall(r"Verified using (.+?): true", verified.stdout),
            "signer_certificate_sha256": re.findall(
                r"^Signer #\d+ certificate SHA-256 digest: ([0-9a-f]+)",
                verified.stdout,
                re.MULTILINE,
            ),
            "source_stamp_certificate_sha256": re.findall(
                r"^Source Stamp Signer certificate SHA-256 digest: ([0-9a-f]+)",
                verified.stdout,
                re.MULTILINE,
            ),
            "publisher_attribution": "Requires independent comparison with a trusted publisher certificate.",
        }
    logger.disable("androguard")
    apk = APK(str(args.apk))
    result = {
        "sha256": hashlib.sha256(args.apk.read_bytes()).hexdigest(),
        "package": apk.get_package(),
        "version_name": apk.get_androidversion_name(),
        "version_code": apk.get_androidversion_code(),
        "certificate_sha256": sorted(
            {
                hashlib.sha256(c).hexdigest()
                for c in apk.get_certificates_der_v2()
                + apk.get_certificates_der_v3()
                + [c.dump() for c in apk.get_certificates_v1()]
            }
        ),
        "signer_note": "Certificate extraction is not APK signature validation or publisher attribution.",
        "signature_verification": signature,
    }
    if args.decompiled:
        base = args.decompiled / "sources" / "com/linkedin/android"
        routes = base / "infra/shared/Routes.java"
        text = routes.read_text()
        result["api_roots"] = sorted(
            set(
                re.findall(r'STR_ROOT\w*\s*=\s*"([^"]+)"', text)
                + re.findall(r'\.path\("(/(?:voyager|zephyr)/api/)"\)', text)
            )
        )
        result["routes"] = [
            {
                "name": match.group(1),
                "path": match.group(2),
                "line": text[: match.start()].count("\n") + 1,
            }
            for match in re.finditer(r'^\s+([A-Z][A-Z_0-9]+)\("([^"]+)"\)', text, re.MULTILINE)
        ]
        result["evidence_files"] = {}
        result["missing_evidence_files"] = []
        for relative in (
            "infra/shared/Routes.java",
            "infra/network/NetworkClientConfigurator.java",
            "networking/cookies/LinkedInHttpCookieManager.java",
            "networking/cookies/CsrfCookieHelper.java",
            "messaging/MessagingRoutes.java",
            "messaging/integration/ConversationFetcher.java",
            "messaging/util/EventCreateBuilderUtil.java",
            "identity/profile/shared/view/ProfileRoutes.java",
            "infra/graphql/BaseGraphQLClient.java",
            "graphqldatamanager/GraphQLQueryRequestBuilder.java",
            "graphqldatamanager/GraphQLRequestBuilder.java",
            "graphqldatamanager/AndroidUriCodec.java",
            "messenger/data/graphql/MessengerGraphQLClient.java",
            "messenger/data/networking/uri/BaseRoute.java",
            "messenger/data/networking/impl/ConversationReadNetworkStoreImpl$getConversationsByCategory$2.java",
            "messenger/data/networking/impl/MessageReadNetworkStoreImpl$getMessagesByConversation$2-simple.java",
            "messenger/data/networking/impl/MessageWriteNetworkStoreImpl$createMessage$2.java",
            "messenger/data/infra/utils/MessageUUIDUtils.java",
            "messenger/data/infra/utils/UUIDUtilsImpl.java",
            "pegasus/gen/messenger/Message.java",
        ):
            path = base / relative
            if path.is_file():
                result["evidence_files"][relative] = hashlib.sha256(path.read_bytes()).hexdigest()
            else:
                result["missing_evidence_files"].append(relative)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({k: v for k, v in result.items() if k not in ("routes", "evidence_files")}))


if __name__ == "__main__":
    main()
