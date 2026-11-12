"""Structured JSON Logger for OmniFlow Python microservices."""

from __future__ import annotations

from datetime import datetime, timezone
import json
import logging
import sys
from typing import Any


class JSONLogFormatter(logging.Formatter):
    """Formats log records as single-line structured JSON matching Go slog output."""

    def __init__(self, service_name: str, environment: str = "development") -> None:
        super().__init__()
        self.service_name = service_name
        self.environment = environment

    def format(self, record: logging.LogRecord) -> str:
        payload: dict[str, Any] = {
            "time": datetime.now(timezone.utc).isoformat(),
            "level": record.levelname,
            "msg": record.getMessage(),
            "service": self.service_name,
            "env": self.environment,
        }
        for key in ("request_id", "tenant_id", "user_id", "correlation_id"):
            val = getattr(record, key, None)
            if val:
                payload[key] = val
        if record.exc_info:
            payload["exception"] = self.formatException(record.exc_info)
        return json.dumps(payload, ensure_ascii=False)


def get_logger(
    service_name: str,
    level: str = "INFO",
    environment: str = "development",
) -> logging.Logger:
    """Create or retrieve a configured JSON logger instance."""
    logger = logging.getLogger(service_name)
    if not logger.handlers:
        handler = logging.StreamHandler(sys.stdout)
        handler.setFormatter(JSONLogFormatter(service_name, environment))
        logger.addHandler(handler)
        logger.propagate = False
    logger.setLevel(getattr(logging, level.upper(), logging.INFO))
    return logger
