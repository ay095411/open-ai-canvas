import { expect, test } from "bun:test";
import { referenceCapabilityItems } from "../src/lib/model-tags";

test("lists reference limits in image, video, audio order", () => {
    const examples = [
        [
            { maxImages: 30, maxVideos: 10, maxAudios: 10 },
            [
                { kind: "image", count: 30 },
                { kind: "video", count: 10 },
                { kind: "audio", count: 10 },
            ],
        ],
        [
            { maxImages: 9, maxVideos: 3, maxAudios: 3 },
            [
                { kind: "image", count: 9 },
                { kind: "video", count: 3 },
                { kind: "audio", count: 3 },
            ],
        ],
        [{ maxImages: 30, maxVideos: 0, maxAudios: 0 }, [{ kind: "image", count: 30 }]],
        [
            { maxImages: 30, maxVideos: 0, maxAudios: 10 },
            [
                { kind: "image", count: 30 },
                { kind: "audio", count: 10 },
            ],
        ],
    ] as const;

    for (const [references, items] of examples) {
        expect(referenceCapabilityItems(references)).toEqual([...items]);
    }
});

test("omits zero, negative, and non-finite reference limits", () => {
    expect(referenceCapabilityItems({ maxImages: 0, maxVideos: 0, maxAudios: 0 })).toEqual([]);
    expect(referenceCapabilityItems({ maxImages: -1, maxVideos: Number.NaN, maxAudios: Number.POSITIVE_INFINITY })).toEqual([]);
    expect(referenceCapabilityItems()).toEqual([]);
});
