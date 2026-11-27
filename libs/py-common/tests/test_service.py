from fastapi.testclient import TestClient

from auralis_common.service import create_app


async def broken() -> None:
    raise RuntimeError("could not connect to db.internal.example:5432")


def test_ready_hides_the_failure_reason():
    client = TestClient(create_app("svc", "test", readiness={"database": broken}))
    resp = client.get("/ready")
    assert resp.status_code == 503
    assert resp.json()["checks"] == {"database": "failed"}
    assert "db.internal" not in resp.text


def test_metrics_token(monkeypatch):
    client = TestClient(create_app("svc", "test"))
    assert client.get("/metrics").status_code == 200
    monkeypatch.setenv("METRICS_TOKEN", "scrape-me")
    assert client.get("/metrics").status_code == 401
    assert client.get("/metrics", headers={"Authorization": "Bearer wrong"}).status_code == 401
    assert client.get("/metrics", headers={"Authorization": "Bearer scrape-me"}).status_code == 200
