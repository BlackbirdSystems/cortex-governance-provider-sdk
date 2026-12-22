import base64
import json
import time

import pytest

from fastapi.testclient import TestClient

from governance_sdk import DynamicProviderApp, FetchDownloadInput, FetchDownloadOutput
from governance_sdk.models import (
    DYNAMIC_PROVIDER_KEY_HEADER,
    DYNAMIC_PROVIDER_SIGNATURE_HEADER,
    DYNAMIC_PROVIDER_TIMESTAMP_HEADER,
)
from governance_sdk.signing import sign_request

SECRET = "test-secret"
PATH = "/v1/provider/fetch-download"
CONTENT = b"0123456789abcdef"


def _unused(*_args, **_kwargs):
    raise AssertionError("not part of this test")


def make_client(seen: list[int]) -> TestClient:
    def fetch_download(payload: FetchDownloadInput) -> FetchDownloadOutput:
        seen.append(payload.offset)
        return FetchDownloadOutput(content_base64=base64.b64encode(CONTENT).decode("ascii"))

    app = DynamicProviderApp(
        provider_name="sample",
        display_name="Sample",
        description="sample provider",
        map_request=_unused,
        resolve_resource=_unused,
        map_scope=_unused,
        parse_settings=_unused,
        compute_binding=_unused,
        fetch_download=fetch_download,
        action_to_tool=lambda action: action,
    )
    return TestClient(app.fastapi)


@pytest.fixture(autouse=True)
def secret(monkeypatch):
    monkeypatch.setenv("GOVERNANCE_SECRET", SECRET)
    monkeypatch.delenv("GOVERNANCE_DYNAMIC_PROVIDER_SECRET", raising=False)


def call(client: TestClient, method: str, path: str, payload: dict | None = None):
    body = json.dumps(payload).encode() if payload is not None else b""
    timestamp = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    headers = {
        DYNAMIC_PROVIDER_TIMESTAMP_HEADER: timestamp,
        DYNAMIC_PROVIDER_KEY_HEADER: "sample",
        DYNAMIC_PROVIDER_SIGNATURE_HEADER: sign_request(method, path, timestamp, body, SECRET.encode()),
        "Content-Type": "application/json",
    }
    return client.request(method, path, content=body, headers=headers)


def post(client: TestClient, offset: int):
    return call(client, "POST", PATH, {"download": {"resource_id": "r"}, "offset": offset})


def test_the_sdk_applies_the_offset_so_the_callback_sees_zero():
    seen: list[int] = []
    response = post(make_client(seen), 10)
    assert response.status_code == 200
    assert base64.b64decode(response.json()["content_base64"]) == b"abcdef"
    assert seen == [0]


def test_an_offset_at_the_end_is_an_empty_tail_and_past_it_is_416():
    client = make_client([])
    assert base64.b64decode(post(client, 16).json()["content_base64"]) == b""
    past = post(client, 17)
    assert past.status_code == 416
    assert past.json()["content_length"] == 16
    assert "past the end" in past.json()["message"]


def test_meta_tells_the_host_downloads_honour_an_offset():
    meta = call(make_client([]), "GET", "/v1/provider/meta").json()
    assert meta["download_offset"] is True
