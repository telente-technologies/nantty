import json
import re
from typing import Any

REPORT_REASON_CODES = {
    "fraud": "scam",
    "sexual_content": "nudity",
    "prohibited_items": "counterfeit",
    "self_harm": "violence",
}
REPORT_KNOWN_REASON_CODES = {"spam", "scam", "nudity", "violence", "hate", "counterfeit", "harassment", "other"}
REPORT_CHAT_TARGET_TYPES = {"message", "conversation", "group"}


def normalize_report_created(data: dict[str, Any], body: dict[str, Any]) -> dict[str, Any]:
    target_type = data.get("targetType")
    target_id = data.get("targetId")
    if target_type == "user":
        target_type = "account"
    elif target_type in REPORT_CHAT_TARGET_TYPES:
        target_type, target_id = "account", data.get("reportedUserId") or target_id
    reason = REPORT_REASON_CODES.get(str(data.get("reason")), str(data.get("reason")))
    return {
        "actorId": data.get("reporterId") or body.get("subject"),
        "payload": {
            "targetId": target_id,
            "targetType": target_type,
            "targetAuthorId": data.get("reportedUserId"),
            "reasonCode": reason if reason in REPORT_KNOWN_REASON_CODES else "other",
        },
    }


SHARE_CHANNELS = {"in_app", "external", "message", "story"}
SAVED_TARGET_TYPES = {"post": "post", "video": "post", "clip": "clip", "product": "product"}


TOPIC_SLUG_PATTERN = re.compile(r"^[a-z0-9_\-]{1,64}$")
MAXIMUM_FORWARDED_TOPICS = 20
UNATTRIBUTED_EVENT_TYPES = {
    "product.purchased",
    "product.viewed",
    "product.clicked",
    "product.addedToCart",
    "search.performed",
}


def item_topics(data: dict[str, Any]) -> dict[str, Any]:
    return {
        key: [slug for slug in data[key] if isinstance(slug, str) and TOPIC_SLUG_PATTERN.match(slug)][
            :MAXIMUM_FORWARDED_TOPICS
        ]
        for key in ("topics", "hashtags")
        if isinstance(data.get(key), list)
    }


def first_present(data: dict[str, Any], *keys: str) -> Any:
    return next((data[key] for key in keys if data.get(key) is not None), None)


def normalize_comment_created(data: dict[str, Any], flat: dict[str, Any]) -> dict[str, Any]:
    post_author = data.get("postAuthorId") or (data.get("recipientUserId") if data.get("target") == "post" else None)
    if post_author is not None and data.get("commentId"):
        flat["eventId"] = f"comment.created:{data.get('commentId')}"
    flat["actorId"] = data.get("authorId")
    flat["payload"] = {
        "postId": data.get("postId"),
        "authorId": post_author,
        "commentId": data.get("commentId"),
        **item_topics(data),
    }
    return flat


def normalize_comment_visibility(data: dict[str, Any], flat: dict[str, Any]) -> dict[str, Any]:
    flat["actorId"] = data.get("commentAuthorId")
    flat["payload"] = {
        "commentId": data.get("commentId"),
        "postId": data.get("postId"),
        "postAuthorId": data.get("actorId"),
    }
    return flat


def normalize_product_viewed(data: dict[str, Any]) -> dict[str, Any]:
    payload = {
        key: data[key] for key in ("productId", "storeId", "categoryId", "sourcePostId") if data.get(key) is not None
    }
    return {"actorId": data.get("actorId"), "payload": payload}


def normalize_product_purchased(data: dict[str, Any]) -> dict[str, Any]:
    payload: dict[str, Any] = {
        "orderId": data.get("orderGroupId"),
        "storeId": data.get("storeId"),
        "items": [
            {"productId": data.get("productId"), "quantity": data.get("quantity"), "unitPrice": data.get("unitPrice")}
        ],
    }
    if data.get("sourcePostId"):
        payload["sourcePostId"] = data["sourcePostId"]
    return {"actorId": data.get("actorId"), "payload": payload}


def normalize_social_engagement(event_type: Any, data: dict[str, Any], flat: dict[str, Any]) -> dict[str, Any] | None:
    if event_type == "post.liked":
        flat["actorId"] = data.get("likedBy")
        flat["payload"] = {"postId": data.get("postId"), "authorId": data.get("authorId"), **item_topics(data)}
    elif event_type == "post.shared":
        channel = data.get("channel")
        flat["actorId"] = data.get("sharedBy")
        flat["payload"] = {
            "postId": data.get("postId"),
            "authorId": data.get("authorId"),
            "channel": channel if channel in SHARE_CHANNELS else ("external" if channel else "in_app"),
            **item_topics(data),
        }
    elif event_type == "comment.created":
        return normalize_comment_created(data, flat)
    elif event_type in ("comment.hidden", "comment.unhidden"):
        return normalize_comment_visibility(data, flat)
    elif event_type == "content.saved":
        flat["actorId"] = first_present(data, "actorId", "accountId", "userId")
        target_type = (
            "clip" if data.get("targetType") == "post" and data.get("kind") == "clip" else data.get("targetType")
        )
        flat["payload"] = {
            "targetId": data.get("targetId"),
            "targetType": SAVED_TARGET_TYPES.get(str(target_type), target_type),
            "authorId": first_present(data, "authorId", "postAuthorId"),
            **item_topics(data),
        }
    elif event_type == "post.viewed":
        flat["actorId"] = first_present(data, "viewerId", "actorId")
        flat["payload"] = {
            "postId": data.get("postId"),
            "authorId": first_present(data, "authorId", "postAuthorId"),
            "dwellMs": data.get("dwellMs") or 0,
            "position": data.get("position"),
            "isProductPost": data.get("isProductPost") is True,
            **item_topics(data),
        }
    elif event_type == "clip.watched":
        flat["actorId"] = first_present(data, "viewerId", "actorId")
        flat["payload"] = {
            "clipId": first_present(data, "clipId", "postId"),
            "creatorId": first_present(data, "creatorId", "authorId", "postAuthorId"),
            "watchFraction": data.get("watchFraction"),
            "loopCount": data.get("loopCount") or 0,
            "durationMs": data.get("durationMs"),
            **item_topics(data),
        }
    else:
        return None
    return flat


REKOGNITION_IMAGE_FORMATS = {"jpeg", "jpg", "png"}


def select_rekognition_compatible_image_key(data: dict[str, Any]) -> str | None:
    variants = data.get("variants")
    if isinstance(variants, list):
        for variant in variants:
            if (
                isinstance(variant, dict)
                and str(variant.get("format", "")).lower() in REKOGNITION_IMAGE_FORMATS
                and isinstance(variant.get("key"), str)
            ):
                return str(variant["key"])
    poster_key = data.get("posterKey")
    if isinstance(poster_key, str) and poster_key.lower().rsplit(".", 1)[-1] in REKOGNITION_IMAGE_FORMATS:
        return poster_key
    return None


SUPPORTED_ENVELOPE_SCHEMA_VERSIONS = frozenset({1})


def normalize_contract_envelope(body: Any) -> Any:
    if not (isinstance(body, dict) and "schemaVersion" in body and isinstance(body.get("data"), dict)):
        return body
    if body.get("schemaVersion") not in SUPPORTED_ENVELOPE_SCHEMA_VERSIONS:
        return body
    data: dict[str, Any] = body["data"]
    event_type = body.get("type")
    flat: dict[str, Any] = {"eventId": body.get("id"), "eventType": event_type, "occurredAt": body.get("occurredAt")}
    if event_type == "gift.sent":
        sender = data.get("sender")
        sender_id = (sender.get("userId") or sender.get("id")) if isinstance(sender, dict) else None
        flat["actorId"] = sender_id or body.get("subject")
        flat["payload"] = {
            "giftId": data.get("giftTransactionId"),
            "creatorId": data.get("receiverUserId"),
            "coinAmount": data.get("totalCoins"),
            "hostContentId": data.get("liveId"),
        }
        return flat
    if event_type == "post.created":
        flat["actorId"] = data.get("authorId") or body.get("subject")
        flat["payload"] = {
            "postId": data.get("postId"),
            "kind": data.get("kind", "post"),
            "text": data.get("text", ""),
            "mediaIds": data.get("mediaIds", []),
        }
        return flat
    if event_type == "post.updated" and isinstance(data.get("text"), str):
        flat["actorId"] = data.get("authorId") or body.get("subject")
        flat["payload"] = {
            "postId": data.get("postId"),
            "kind": data.get("kind", "post"),
            "text": data["text"],
            "mediaIds": data.get("mediaIds", []),
        }
        return flat
    if event_type == "media.processed":
        flat["actorId"] = data.get("ownerId") or body.get("subject")
        flat["payload"] = {
            "mediaId": data.get("mediaId"),
            "purpose": data.get("purpose"),
            "kind": data.get("kind"),
            "imageKey": select_rekognition_compatible_image_key(data),
        }
        return flat
    if event_type == "product.purchased":
        return {**flat, **normalize_product_purchased(data)}
    if event_type == "product.viewed":
        return {**flat, **normalize_product_viewed(data)}
    if event_type == "product.clicked":
        flat["actorId"] = data.get("actorId")
        flat["payload"] = {
            key: data[key]
            for key in ("productId", "storeId", "categoryId", "queryHash", "resultCount", "position", "surface")
            if data.get(key) is not None
        }
        return flat
    if event_type == "product.addedToCart":
        flat["actorId"] = data.get("actorId")
        flat["payload"] = {
            key: data[key] for key in ("productId", "storeId", "quantity", "sourcePostId") if data.get(key) is not None
        }
        return flat
    if event_type == "search.performed":
        flat["actorId"] = data.get("actorId")
        flat["payload"] = {
            key: data[key]
            for key in ("queryHash", "resultCount", "clickedItemId", "clickedItemType")
            if data.get(key) is not None
        }
        return flat
    if event_type == "report.created":
        return {**flat, **normalize_report_created(data, body)}
    social = normalize_social_engagement(event_type, data, flat)
    if social is not None:
        return social
    if event_type == "message.sent":
        recipients = data.get("recipientIds") or []
        flat["actorId"] = data.get("senderId") or body.get("subject")
        flat["payload"] = {
            "recipientId": recipients[0] if recipients else None,
            "conversationId": data.get("conversationId"),
        }
        return flat
    if event_type == "follow.created":
        flat["actorId"] = data.get("followerId") or body.get("subject")
        flat["payload"] = {"targetAccountId": data.get("followeeId"), "targetKind": "user"}
        return flat
    if event_type == "store.followed":
        flat["actorId"] = data.get("followerId") or body.get("subject")
        flat["payload"] = {"targetAccountId": data.get("storeId"), "targetKind": "store"}
        return flat
    if event_type == "block.created":
        flat["actorId"] = data.get("blockerId") or body.get("subject")
        flat["payload"] = {"blockedAccountId": data.get("blockedId")}
        return flat
    flat["actorId"] = data.get("accountId") or body.get("subject")
    flat["payload"] = {"consentType": data["consentType"]} if "consentType" in data else {}
    return flat


def is_unattributed_purchase(normalized_body: Any) -> bool:
    return (
        isinstance(normalized_body, dict)
        and normalized_body.get("eventType") in UNATTRIBUTED_EVENT_TYPES
        and not normalized_body.get("actorId")
    )


def unwrap_queue_message_body(parsed_body: Any) -> Any:
    if isinstance(parsed_body, dict) and isinstance(parsed_body.get("Message"), str) and "eventType" not in parsed_body:
        parsed_body = json.loads(parsed_body["Message"])
    return normalize_contract_envelope(parsed_body)
