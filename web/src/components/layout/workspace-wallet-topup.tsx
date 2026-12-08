import { Button, Skeleton } from "antd";
import { Check, Coins, CreditCard, Crown, Gift, HardDrive, ShieldCheck, ShoppingBag, TicketCheck } from "lucide-react";
import { useEffect, useRef, type ReactNode } from "react";

import { formatCredits } from "@/constant/credits";
import { formatStorageCapacity, formatStorageDuration } from "@/lib/account-storage-usage";
import { cn } from "@/lib/utils";
import { formatPaymentAmount, type PaymentProvider, type TopupProduct, type TopupProductKind } from "@/services/api/payments";
import { translate } from "@/i18n";
import { MembershipSchedule } from "@/components/payment/membership";
import type { MembershipStatus } from "@/services/api/membership";

import "./workspace-wallet-topup.css";

export type TopupCategory = "all" | TopupProductKind;

const KIND_META: Record<TopupProductKind, { label: string; description: string; icon: typeof Coins }> = {
    membership: { label: "会员卡", description: "按期绑定用户组并赠送积分，支付后立即生效。", icon: Crown },
    credits: { label: "加油包", description: "用于模型生成、Agent 与工具调用，按实际用量扣减。", icon: Coins },
    storage: { label: "存储空间", description: "扩充素材文件与 Agent 会话附件的总容量，支付后立即生效。", icon: HardDrive },
};

function productAvailability(product: TopupProduct) {
    if (product.saleStatus === "upcoming") return `${product.saleStartAt ? new Date(product.saleStartAt).toLocaleString("zh-CN", { hour12: false, month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" }) : "待定"} 开售`;
    if (product.saleStatus === "ended") return "已结束";
    if (product.saleStatus === "sold_out") return "已售罄";
    if (product.saleStrategy === "inventory") return `剩余 ${product.stockRemaining ?? 0} 份`;
    if (product.saleStrategy === "periodic") return `每 ${product.periodDays} 天限购 ${product.periodPurchaseLimit} 次`;
    if (product.saleStrategy === "timed" && product.saleEndAt) return `${new Date(product.saleEndAt).toLocaleString("zh-CN", { hour12: false, month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" })} 截止`;
    return "";
}

/** 选中商品的权益摘要，结算栏与卡片共用。 */
export function topupProductValue(product: TopupProduct) {
    if (product.kind === "membership") {
        // 没有赠分的卡不显示「赠 0 积分」，只报时长与用户组。
        const days = translate("membership.duration", { days: product.membershipDays ?? 0 });
        const access = translate("membership.access", { group: product.membershipGroup || "" });
        if (product.creditsMicrocredits > 0) return translate("membership.offer", { days: product.membershipDays ?? 0, group: product.membershipGroup || "", credits: formatCredits(product.creditsMicrocredits, 6) });
        return `${days} · ${access}`;
    }
    return product.kind === "storage" ? `+${formatStorageCapacity(product.storageBytes)}` : `${formatCredits(product.creditsMicrocredits, 6)} 积分`;
}

/** 会员卡用独立的卡面：按时长售卖，赠分只是附加权益。 */
function MembershipCard({ product, selected, onSelect }: { product: TopupProduct; selected: boolean; onSelect: () => void }) {
    return (
        <button type="button" className="wallet-membership-card" data-plan={product.id} aria-pressed={selected} disabled={!product.canPurchase} onClick={onSelect}>
            <span className="wallet-membership-heading">
                <span className="wallet-membership-emblem" aria-hidden="true">
                    <Crown />
                </span>
                <strong>{product.name}</strong>
                <span className="wallet-membership-choice" aria-hidden="true">
                    {selected && <Check />}
                </span>
            </span>
            <span className="wallet-membership-rate">
                <b>{formatPaymentAmount(product.amountFen, product.currency)}</b>
                <span>/ {translate("membership.duration", { days: product.membershipDays ?? 0 })}</span>
            </span>
            <span className="wallet-membership-benefits">
                <span>
                    <ShieldCheck aria-hidden="true" />
                    {translate("membership.access", { group: product.membershipGroup || "" })}
                </span>
                {product.creditsMicrocredits > 0 ? (
                    <span>
                        <Gift aria-hidden="true" />
                        {translate("membership.cardBonus", { credits: formatCredits(product.creditsMicrocredits, 6) })}
                    </span>
                ) : null}
            </span>
        </button>
    );
}

function ProductCard({ product, selected, onSelect }: { product: TopupProduct; selected: boolean; onSelect: () => void }) {
    const Icon = KIND_META[product.kind].icon;
    const availability = productAvailability(product);
    return (
        <button
            type="button"
            className={cn("wallet-topup-card", `is-${product.kind}`, selected && "is-selected")}
            aria-pressed={selected}
            disabled={!product.canPurchase}
            title={product.description ? `${product.name}：${product.description}` : product.name}
            onClick={onSelect}
        >
            <span className="wallet-topup-card-head">
                <span className="wallet-topup-kind-icon is-small" aria-hidden="true">
                    <Icon />
                </span>
                <span className="wallet-topup-card-name">{product.name}</span>
                {selected ? <Check className="wallet-topup-card-check" aria-hidden="true" /> : null}
            </span>
            <span className="wallet-topup-card-value">{topupProductValue(product)}</span>
            <span className="wallet-topup-card-foot">
                <span className="wallet-topup-card-meta">
                    {product.kind === "storage" ? <span className="wallet-topup-chip">{formatStorageDuration(product.storageDurationDays)}</span> : null}
                    {availability ? <span className={cn("wallet-topup-chip", !product.canPurchase && "is-muted")}>{availability}</span> : null}
                </span>
                <span className="wallet-topup-card-price">
                    <small>{product.currency === "USD" ? "$" : "¥"}</small>
                    {(product.amountFen / 100).toFixed(2)}
                </span>
            </span>
        </button>
    );
}

function TopupGroup({ kind, products, selectedProductId, onSelectProduct, belowCards }: { kind: TopupProductKind; products: TopupProduct[]; selectedProductId: string; onSelectProduct: (id: string) => void; belowCards?: ReactNode }) {
    const meta = KIND_META[kind];
    const Icon = meta.icon;
    const Card = kind === "membership" ? MembershipCard : ProductCard;
    return (
        <section className={cn("wallet-topup-group", `is-${kind}`)} data-topup-kind={kind} aria-labelledby={`wallet-topup-group-${kind}`}>
            <header className="wallet-topup-group-head">
                <span className="wallet-topup-kind-icon is-small" aria-hidden="true">
                    <Icon />
                </span>
                <div>
                    <h3 id={`wallet-topup-group-${kind}`}>{kind === "membership" ? meta.label : `${meta.label}套餐`}</h3>
                    <p title={meta.description}>{meta.description}</p>
                </div>
            </header>
            {products.length ? (
                <div className="wallet-topup-grid">
                    {products.map((product) => (
                        <Card key={product.id} product={product} selected={selectedProductId === product.id} onSelect={() => onSelectProduct(product.id)} />
                    ))}
                </div>
            ) : (
                // 两个分类的空态保持同一形态：一行主文案 +（存储）一行补充说明，不再给存储单独做图标卡。
                <div className="wallet-topup-group-empty">
                    <span>{kind === "storage" ? "当前暂未上架专属扩容套餐" : kind === "membership" ? "暂无在售会员卡" : `暂未上架${meta.label}套餐`}</span>
                    {kind === "storage" ? <small>账号基础容量可正常使用。如需大容量团队或商业归档存储，可使用卡密兑换或联系管理员。</small> : null}
                </div>
            )}
            {belowCards}
        </section>
    );
}

export function WalletTopupPanel({
    loading,
    products,
    providers,
    focusKind,
    focusToken,
    selectedProduct,
    onSelectProduct,
    selectedProviderId,
    onSelectProvider,
    creating,
    onPay,
    onGoRedeem,
    membership,
    membershipError,
}: {
    loading: boolean;
    products: TopupProduct[];
    providers: PaymentProvider[];
    /** 从容量入口进入时滚动到对应分组；focusToken 变化时重新定位。 */
    focusKind?: TopupProductKind;
    /** 当前会员时段，用于展示续费接续排期。 */
    membership?: MembershipStatus;
    membershipError?: string;
    focusToken?: number;
    selectedProduct?: TopupProduct;
    onSelectProduct: (id: string) => void;
    selectedProviderId: string;
    onSelectProvider: (id: string) => void;
    creating: boolean;
    onPay: () => void;
    /** 空态里的「去兑换卡密」：切到兑换标签页。 */
    onGoRedeem?: () => void;
}) {
    const groupsRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (loading || !focusKind) return;
        const container = groupsRef.current;
        const target = container?.querySelector<HTMLElement>(`[data-topup-kind="${focusKind}"]`);
        if (!container || !target) return;
        // 只滚动分组列表本身。scrollIntoView 会连带滚动 overflow: hidden 的祖先（弹窗外壳、内容区），
        // 把页头和页签推出可视区且无法滚回。
        const top = target.getBoundingClientRect().top - container.getBoundingClientRect().top + container.scrollTop;
        container.scrollTo({ top, behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
    }, [loading, focusKind, focusToken]);

    if (loading) {
        return (
            <div className="workspace-wallet-content wallet-topup">
                <Skeleton active paragraph={{ rows: 6 }} />
            </div>
        );
    }

    // 一件可售套餐都没有时，整个标签页只给一个空态：
    // 原来「空分组 + 空态卡 + 底部支付提示」三块说的是同一件事，还各自撑出一片灰框。
    if (!products.length) {
        return (
            <div className="workspace-wallet-content wallet-topup">
                <div className="wallet-topup-empty">
                    <span className="wallet-topup-empty-icon" aria-hidden="true">
                        <ShoppingBag />
                    </span>
                    <strong>暂未上架可充值套餐</strong>
                    <p>
                        当前没有可在线购买的积分或存储空间套餐。
                        <br />
                        已有容量与权益不受影响，也可联系管理员获取支持。
                    </p>
                    <div className="wallet-topup-empty-actions">
                        {onGoRedeem ? (
                            <Button type="primary" icon={<TicketCheck className="size-4" />} onClick={onGoRedeem}>
                                去兑换卡密
                            </Button>
                        ) : null}
                    </div>
                </div>
            </div>
        );
    }

    const byKind: Record<TopupProductKind, TopupProduct[]> = {
        membership: products.filter((item) => item.kind === "membership").sort((a, b) => (a.membershipDays ?? a.sortOrder) - (b.membershipDays ?? b.sortOrder)),
        credits: products.filter((item) => item.kind === "credits"),
        storage: products.filter((item) => item.kind === "storage"),
    };
    // 只展示有商品的分类；存储分类即使没有商品也保留分组，空态里指引改走卡密兑换或联系管理员。
    const kinds = (["membership", "credits", "storage"] as const).filter((kind) => byKind[kind].length || kind === "storage" || (kind === "membership" && Boolean(membership?.periods.length || membershipError)));
    const selectedKind = selectedProduct ? KIND_META[selectedProduct.kind] : null;
    const SelectedIcon = selectedKind?.icon;

    return (
        <div className="workspace-wallet-content wallet-topup">
            <div ref={groupsRef} className="wallet-topup-groups">
                {kinds.map((kind) => (
                    <TopupGroup
                        key={kind}
                        kind={kind}
                        products={byKind[kind]}
                        selectedProductId={selectedProduct?.id || ""}
                        onSelectProduct={onSelectProduct}
                        belowCards={
                            kind === "membership"
                                ? membershipError
                                    ? <p className="wallet-membership-error" role="alert">{membershipError}</p>
                                    : membership
                                      ? <MembershipSchedule state={membership} selected={selectedProduct} />
                                      : null
                                : null
                        }
                    />
                ))}
            </div>

            <footer className="wallet-topup-checkout">
                <div className={cn("wallet-topup-checkout-summary", selectedProduct && `is-${selectedProduct.kind}`)}>
                    {selectedProduct && SelectedIcon ? (
                        <>
                            <span className="wallet-topup-kind-icon" aria-hidden="true">
                                <SelectedIcon />
                            </span>
                            <span>
                                <strong>{selectedProduct.name}</strong>
                                <small>
                                    {topupProductValue(selectedProduct)}
                                    {selectedProduct.kind === "storage" ? ` · ${formatStorageDuration(selectedProduct.storageDurationDays)}` : ""}
                                </small>
                            </span>
                            <b>{formatPaymentAmount(selectedProduct.amountFen, selectedProduct.currency)}</b>
                        </>
                    ) : (
                        <span className="wallet-topup-checkout-hint">选择一个套餐</span>
                    )}
                </div>
                {providers.length ? (
                    <div className="workspace-wallet-providers" role="radiogroup" aria-label="支付方式">
                        {providers.map((provider) => (
                            <button key={provider.id} type="button" role="radio" aria-checked={selectedProviderId === provider.id} className={selectedProviderId === provider.id ? "is-selected" : ""} onClick={() => onSelectProvider(provider.id)}>
                                <CreditCard />
                                {provider.name}
                            </button>
                        ))}
                    </div>
                ) : (
                    <span className="wallet-topup-checkout-hint">暂无可用支付渠道，请联系管理员</span>
                )}
                <Button type="primary" size="large" loading={creating} disabled={!selectedProduct || !selectedProduct.canPurchase || !providers.length || !selectedProviderId} onClick={onPay}>
                    立即支付
                </Button>
            </footer>
        </div>
    );
}
