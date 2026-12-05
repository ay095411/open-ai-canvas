export const modelTagColors = [
    { value: "purple", label: "紫色" },
    { value: "blue", label: "蓝色" },
    { value: "green", label: "绿色" },
    { value: "gold", label: "金色" },
    { value: "orange", label: "橙色" },
    { value: "pink", label: "粉色" },
] as const;

export type ModelTag = { text: string; color: (typeof modelTagColors)[number]["value"] };

export type ReferenceCapabilityKind = "image" | "video" | "audio";

export type ReferenceCapability = { kind: ReferenceCapabilityKind; count: number };

/** 模型可识别的输入类型与上限。只返回真实声明过的能力，不补占位。 */
export function referenceCapabilityItems(references?: { maxImages?: number; maxVideos?: number; maxAudios?: number }): ReferenceCapability[] {
    if (!references) return [];
    const counts: Array<[ReferenceCapabilityKind, number | undefined]> = [
        ["image", references.maxImages],
        ["video", references.maxVideos],
        ["audio", references.maxAudios],
    ];
    return counts.flatMap(([kind, count]) => (typeof count === "number" && Number.isFinite(count) && count > 0 ? [{ kind, count }] : []));
}
