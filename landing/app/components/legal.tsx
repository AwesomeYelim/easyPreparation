import type { ReactNode } from "react";
import { BUSINESS, POLICY_DATE } from "../lib/business";

// 약관·정책 문서 공통 틀 (이용약관 · 개인정보처리방침 · 환불 규정)
export function LegalPage({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <section className="mx-auto flex max-w-[760px] flex-col gap-8 px-6 pb-24 pt-20">
      <div className="flex flex-col gap-2">
        <h1 className="text-3xl font-extrabold tracking-[-0.02em] text-white md:text-[40px]">
          {title}
        </h1>
        <p className="text-sm text-dim">시행일: {POLICY_DATE}</p>
      </div>
      <div className="flex flex-col gap-8 text-[15px] leading-[1.8] text-muted">
        {children}
      </div>
    </section>
  );
}

export function Clause({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-2.5">
      <h2 className="text-lg font-bold text-white">{title}</h2>
      {children}
    </div>
  );
}

export function Items({ items }: { items: ReactNode[] }) {
  return (
    <ul className="flex list-disc flex-col gap-1.5 pl-5">
      {items.map((it, i) => (
        <li key={i}>{it}</li>
      ))}
    </ul>
  );
}

// 문의처 — 이메일이 아직 없으면 사이트 하단 안내로 대신한다
export function ContactText() {
  return BUSINESS.email ? (
    <a href={`mailto:${BUSINESS.email}`} className="text-accent-light hover:text-white">
      {BUSINESS.email}
    </a>
  ) : (
    <>사이트 하단의 연락처</>
  );
}
