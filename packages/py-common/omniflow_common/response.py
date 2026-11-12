"""Standardized API Response Envelopes and Event Contracts for OmniFlow."""

from __future__ import annotations

from datetime import datetime, timezone
import math
from typing import Any
import uuid


def _utc_now() -> str:
    return datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")


def api_success(
    data: Any,
    message: str = "OK",
    request_id: str | None = None,
) -> dict[str, Any]:
    """Build a standard OmniFlow success response dictionary."""
    resp: dict[str, Any] = {
        "success": True,
        "message": message,
        "data": data,
        "timestamp": _utc_now(),
    }
    if request_id:
        resp["request_id"] = request_id
    return resp


def api_paginated(
    data: list[Any],
    page: int,
    per_page: int,
    total_items: int,
    message: str = "OK",
    request_id: str | None = None,
) -> dict[str, Any]:
    """Build a paginated OmniFlow response dictionary."""
    page = max(1, page)
    per_page = max(1, per_page)
    total_pages = math.ceil(total_items / per_page) if total_items > 0 else 0
    resp = api_success(data=data, message=message, request_id=request_id)
    resp["meta"] = {
        "current_page": page,
        "per_page": per_page,
        "total_items": total_items,
        "total_pages": total_pages,
    }
    return resp


def api_error(
    code: str,
    message: str,
    details: dict[str, Any] | None = None,
    request_id: str | None = None,
) -> dict[str, Any]:
    """Build a standard OmniFlow error response dictionary."""
    err_obj: dict[str, Any] = {
        "code": code,
        "message": message,
    }
    if details:
        err_obj["details"] = details
    resp: dict[str, Any] = {
        "success": False,
        "error": err_obj,
        "timestamp": _utc_now(),
    }
    if request_id:
        resp["request_id"] = request_id
    return resp


def build_event_envelope(
    event_type: str,
    source_service: str,
    tenant_id: str,
    payload: dict[str, Any],
    correlation_id: str | None = None,
) -> dict[str, Any]:
    """Create a standardized SAGA domain event envelope."""
    return {
        "event_id": f"evt-{uuid.uuid4().hex[:12]}",
        "event_type": event_type,
        "source_service": source_service,
        "tenant_id": tenant_id,
        "correlation_id": correlation_id or f"corr-{uuid.uuid4().hex[:12]}",
        "occurred_at": _utc_now(),
        "payload": payload,
    }
