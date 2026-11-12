"""Unit tests for omniflow_common shared package."""

import json
import logging
import unittest

from omniflow_common import (
    api_error,
    api_paginated,
    api_success,
    build_event_envelope,
)
from omniflow_common.logger import JSONLogFormatter


class TestOmniFlowCommon(unittest.TestCase):
    def test_api_success_envelope(self) -> None:
        res = api_success({"status": "healthy"}, message="Service alive", request_id="req-01")
        self.assertTrue(res["success"])
        self.assertEqual(res["data"]["status"], "healthy")
        self.assertEqual(res["request_id"], "req-01")

    def test_api_paginated_envelope(self) -> None:
        res = api_paginated(["item1", "item2"], page=1, per_page=10, total_items=25)
        self.assertTrue(res["success"])
        self.assertEqual(res["meta"]["total_pages"], 3)
        self.assertEqual(res["meta"]["total_items"], 25)

    def test_api_error_envelope(self) -> None:
        res = api_error("ERR_UNAUTHORIZED", "Invalid token", {"header": "Authorization"})
        self.assertFalse(res["success"])
        self.assertEqual(res["error"]["code"], "ERR_UNAUTHORIZED")

    def test_event_envelope_contract(self) -> None:
        env = build_event_envelope(
            event_type="payment.succeeded",
            source_service="payment-service",
            tenant_id="tnt-01",
            payload={"order_id": "ord-123", "amount_paid": 150000},
        )
        self.assertEqual(env["event_type"], "payment.succeeded")
        self.assertEqual(env["payload"]["order_id"], "ord-123")
        self.assertTrue(env["event_id"].startswith("evt-"))

    def test_json_log_formatter(self) -> None:
        formatter = JSONLogFormatter("payment-service", "test")
        record = logging.LogRecord(
            name="payment-service",
            level=logging.INFO,
            pathname=__file__,
            lineno=10,
            msg="webhook verified",
            args=(),
            exc_info=None,
        )
        record.request_id = "req-xyz"
        output = json.loads(formatter.format(record))
        self.assertEqual(output["service"], "payment-service")
        self.assertEqual(output["request_id"], "req-xyz")
        self.assertEqual(output["msg"], "webhook verified")


if __name__ == "__main__":
    unittest.main()
