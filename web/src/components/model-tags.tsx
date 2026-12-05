import { AudioLines, Film, Image as ImageIcon } from "lucide-react";
import type { ModelTag, ReferenceCapability, ReferenceCapabilityKind } from "@/lib/model-tags";
import "@/styles/shared/model-tags.css";

export function ModelTags({ tags }: { tags?: ModelTag[] }) {
    if (!tags?.length) return null;
    return <span className="model-tags" aria-label="模型标签">
        {tags.map((tag, index) => <span key={`${tag.text}-${index}`} className="model-tag" data-color={tag.color}>{tag.text}</span>)}
    </span>;
}

const referenceIcons = { image: ImageIcon, video: Film, audio: AudioLines } as const;
const referenceNouns: Record<ReferenceCapabilityKind, string> = { image: "图片", video: "视频", audio: "音频" };
const referenceVideoNouns: Record<ReferenceCapabilityKind, string> = { image: "参考图", video: "参考视频", audio: "参考音频" };

function referenceCapabilityText(kind: ReferenceCapabilityKind, count: number, capability?: string) {
    const understanding = capability === "text" || capability === "audio";
    const noun = (understanding ? referenceNouns : referenceVideoNouns)[kind];
    const unit = kind === "image" ? "张" : "段";
    const action = understanding ? "可识别" : "可参考";
    return `${action}${noun} · 最多 ${count} ${unit}`;
}

/**
 * 模型输入能力：图标 + 上限，替代原先「图×1」这种纯文字色块。
 * 仅作为元信息提示，不参与选中/禁用态。
 */
export function ModelReferenceBadges({
    items,
    capability,
    color,
}: {
    items?: ReferenceCapability[];
    capability?: string;
    color?: string;
}) {
    if (!items?.length) return null;
    return (
        <span className="model-reference-badges" style={color ? { color } : undefined} aria-label="模型可识别的输入类型">
            {items.map((item) => {
                const Icon = referenceIcons[item.kind];
                const text = referenceCapabilityText(item.kind, item.count, capability);
                return (
                    <span key={item.kind} className="model-reference-badge" title={text} aria-label={text}>
                        <Icon aria-hidden="true" />
                        <span className="model-reference-count">{item.count}</span>
                    </span>
                );
            })}
        </span>
    );
}
