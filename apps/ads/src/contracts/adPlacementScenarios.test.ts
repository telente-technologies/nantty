import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { AdPlacement } from "@/types/campaign.type";
import type { CreativeMedia } from "@/types/creative.type";
import { checkCreativeFitForPlacement, describeWhyCreativeCannotRunAnywhere, listPlacementsWhereCreativeCanRun, type CreativeShape } from "@/utils/adPlacementRules.util";

const allPlacements: readonly AdPlacement[] = ["feed", "clips", "mart", "search", "stories", "live"];
const media = (overrides: Partial<CreativeMedia> = {}): CreativeMedia => ({ id: "m", kind: "video", url: "https://cdn.example/m", posterUrl: null, width: 1080, height: 1920, durationSeconds: 15, ...overrides });
const shape = (overrides: Partial<CreativeShape> = {}): CreativeShape => ({ sourceType: "upload", media: [media()], hasProduct: false, hasLiveStream: false, ...overrides });

describe("ad placement scenarios", () => {
  it("runs a short vertical video in Reels and stories but not the feed", () => {
    assert.deepEqual(listPlacementsWhereCreativeCanRun(shape(), allPlacements), ["clips", "stories"]);
  });

  it("runs a landscape video in the feed and letterboxes it in Reels", () => {
    const landscape = shape({ media: [media({ width: 1920, height: 1080 })] });
    assert.equal(checkCreativeFitForPlacement(landscape, "feed").status, "ready");
    assert.match(checkCreativeFitForPlacement(landscape, "clips").message, /letterboxed/);
    assert.equal(checkCreativeFitForPlacement(landscape, "clips").status, "adjusted");
  });

  it("limits vertical Reels to 90 seconds and Reels to at least 3 seconds", () => {
    assert.equal(checkCreativeFitForPlacement(shape({ media: [media({ durationSeconds: 3 })] }), "clips").status, "ready");
    assert.equal(checkCreativeFitForPlacement(shape({ media: [media({ durationSeconds: 90 })] }), "clips").status, "ready");
    assert.equal(checkCreativeFitForPlacement(shape({ media: [media({ durationSeconds: 91 })] }), "clips").status, "blocked");
    assert.equal(checkCreativeFitForPlacement(shape({ media: [media({ durationSeconds: 2 })] }), "clips").status, "blocked");
  });

  it("uses the story image layout and crops oversized feed images", () => {
    const vertical = shape({ media: [media({ kind: "image", durationSeconds: null })] });
    assert.match(checkCreativeFitForPlacement(vertical, "stories").message, /Full-screen story image/);
    assert.equal(checkCreativeFitForPlacement(vertical, "feed").status, "adjusted");
    assert.equal(checkCreativeFitForPlacement(vertical, "clips").status, "blocked");
    const square = shape({ media: [media({ kind: "image", width: 1000, height: 1000, durationSeconds: null })] });
    assert.match(checkCreativeFitForPlacement(square, "stories").message, /blurred background/);
    assert.equal(checkCreativeFitForPlacement(square, "feed").status, "ready");
    assert.equal(checkCreativeFitForPlacement(square, "stories").status, "adjusted");
  });

  it("only promotes live streams in live discovery, the feed and between reels", () => {
    const live = shape({ media: [], hasLiveStream: true });
    assert.deepEqual(listPlacementsWhereCreativeCanRun(live, allPlacements), ["feed", "clips", "live"]);
    assert.equal(checkCreativeFitForPlacement(shape(), "live").status, "blocked");
  });

  it("shows product ads as marketplace and search tiles", () => {
    const product = shape({ hasProduct: true, media: [media({ kind: "image", width: 1000, height: 1000 })] });
    assert.equal(checkCreativeFitForPlacement(product, "mart").status, "ready");
    assert.equal(checkCreativeFitForPlacement(product, "search").status, "ready");
    assert.equal(checkCreativeFitForPlacement(shape(), "mart").status, "blocked");
  });

  it("keeps carousels, store and app-install ads out of unsupported surfaces", () => {
    assert.equal(checkCreativeFitForPlacement(shape({ creativeType: "carousel" }), "clips").status, "blocked");
    assert.equal(checkCreativeFitForPlacement(shape({ sourceType: "store" }), "clips").status, "blocked");
    assert.equal(checkCreativeFitForPlacement(shape({ creativeType: "app_install" }), "live").status, "blocked");
  });

  it("explains when a creative cannot run anywhere", () => {
    assert.match(describeWhyCreativeCannotRunAnywhere(shape({ media: [] }), ["feed"]) ?? "", /cannot run in any chosen placement/);
    assert.equal(describeWhyCreativeCannotRunAnywhere(shape(), ["clips"]), null);
  });
});
