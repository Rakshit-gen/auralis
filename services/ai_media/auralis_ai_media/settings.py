from __future__ import annotations

from auralis_common.settings import BaseServiceSettings


class Settings(BaseServiceSettings):
    ai_media_database_url: str
    ai_media_http_addr: str = "0.0.0.0:8085"

    content_service_url: str
    user_service_url: str = ""

    s3_endpoint: str
    s3_access_key: str
    s3_secret_key: str
    s3_bucket: str = "auralis-media"
    s3_region: str = "us-east-1"
    s3_use_ssl: bool = False

    # AI providers. Groq is never required.
    groq_api_key: str = ""
    groq_model: str = "openai/gpt-oss-20b"
    ai_default_provider: str = "auto"  # auto | local | groq

    # TTS. Piper neural voices are used when the models and binary are present,
    # else espeak-ng. piper_bin defaults to PIPER_BIN or `piper` on PATH.
    piper_voices_dir: str = ""
    piper_bin: str = ""

    ai_media_run_worker: bool = True
    ai_media_work_dir: str = "/tmp/auralis-media"
    ai_media_max_attempts: int = 3
    # Series a creator may start per day. Each one is several LLM calls and
    # TTS for every episode; admins are exempt.
    ai_media_series_per_day: int = 3
    # Episode generations (and regenerations) a creator may request per day.
    ai_media_episodes_per_day: int = 24

    @property
    def port(self) -> int:
        return int(self.ai_media_http_addr.rsplit(":", 1)[-1])
