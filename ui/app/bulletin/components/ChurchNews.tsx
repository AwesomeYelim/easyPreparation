import React, { useState } from "react";
import { WorshipOrderItem } from "@/types";
import { deleteNode, findNode, insertSiblingNode, rekeyChildren, replaceChildren, updateNode } from "@/lib/treeUtils";
import ConfirmModal from "@/components/ConfirmModal";

export interface ChurchNewsProps {
  handleValueChange: (key: string, { newObj, newLead }: { newObj: string; newLead?: string }) => void;
  selectedDetail: WorshipOrderItem;
  setSelectedDetail: React.Dispatch<React.SetStateAction<WorshipOrderItem>>;
  setSelectedItems: React.Dispatch<React.SetStateAction<WorshipOrderItem[]>>;
}

const NEW_TITLE = "새 소식";

// 하위 항목이 있는 묶음의 key 를 모은다 (처음부터 펼쳐 두기 위해)
const groupKeys = (items: WorshipOrderItem[] = []): string[] =>
  items.flatMap((n) => (n.children ? [n.key, ...groupKeys(n.children)] : []));

const ChurchNews = ({ selectedDetail, setSelectedDetail, setSelectedItems }: ChurchNewsProps) => {
  // 지금 고치고 있는 항목 — 그 칩 바로 아래에 제목·내용 입력칸이 열린다
  const [editKey, setEditKey] = useState<string | null>(null);
  const [expandedKeys, setExpandedKeys] = useState(() => new Set<string>(groupKeys(selectedDetail?.children)));
  const [confirmDelete, setConfirmDelete] = useState<{ key: string; title: string } | null>(null);
  const [dragKey, setDragKey] = useState<string | null>(null);
  const [overKey, setOverKey] = useState<string | null>(null);

  const handleModifyChild = (action: "DELETE" | "ADD", childKey: string) => {
    switch (action) {
      case "DELETE":
        setSelectedDetail((prev) => {
          if (!prev) return prev;
          return { ...prev, children: deleteNode(prev.children || [], childKey) };
        });

        setSelectedItems((prevItems) => deleteNode(prevItems, childKey));
        setEditKey((k) => (k === childKey ? null : k));
        break;
      case "ADD":
        const keys = childKey.split(".");
        const lastKey = parseInt(keys[keys.length - 1], 10);
        const newKey = `${keys.slice(0, -1).join(".")}.${lastKey + 1}`;

        // 폼을 거치지 않고 그 자리에 바로 만든 뒤 제목 칸을 연다
        const newChild: WorshipOrderItem = {
          key: newKey,
          title: NEW_TITLE,
          info: "c-edit",
          obj: "",
          children: [
            {
              key: `${newKey}.0`,
              title: "-",
              info: "c-edit",
              obj: "",
            },
          ],
        };

        setSelectedDetail((prev) => {
          if (!prev) return prev;
          return { ...prev, children: insertSiblingNode(prev.children || [], newChild) };
        });
        setSelectedItems((prevItems) => insertSiblingNode(prevItems, newChild));
        setEditKey(newKey);
    }
  };

  // 제목·내용 고치기 — 화면에 보이는 항목과 전체 순서 양쪽에 같이 반영한다
  const updateField = (key: string, patch: Partial<WorshipOrderItem>) => {
    setSelectedDetail((prev) => (prev ? { ...prev, children: updateNode(prev.children || [], key, patch) } : prev));
    setSelectedItems((prevItems) => updateNode(prevItems, key, patch));
  };

  // 끌어서 순서 바꾸기 — 같은 묶음(같은 부모) 안에서만 옮긴다. 옮긴 뒤 key 를 위치에 맞게 다시 매긴다
  const parentOf = (key: string) => key.split(".").slice(0, -1).join(".");
  const moveSibling = (fromKey: string, toKey: string) => {
    if (!selectedDetail?.children || fromKey === toKey) return;
    const parentKey = parentOf(fromKey);
    if (parentKey !== parentOf(toKey)) return;
    const isTop = parentKey === selectedDetail.key;
    const siblings = isTop ? selectedDetail.children : findNode(selectedDetail.children, parentKey)?.children;
    if (!siblings) return;
    const from = siblings.findIndex((n) => n.key === fromKey);
    const to = siblings.findIndex((n) => n.key === toKey);
    if (from < 0 || to < 0) return;

    const arr = [...siblings];
    const [moved] = arr.splice(from, 1);
    arr.splice(to, 0, moved);
    const rekeyed = rekeyChildren(parentKey, arr);

    // key 가 다시 매겨지므로, 편집 중인 항목과 펼쳐 둔 묶음이 옛 key 를 가리키지 않게 새 key 로 옮긴다
    const keyMap = new Map<string, string>();
    const collect = (before: WorshipOrderItem[], after: WorshipOrderItem[]) =>
      before.forEach((n, i) => {
        keyMap.set(n.key, after[i].key);
        if (n.children && after[i].children) collect(n.children, after[i].children!);
      });
    collect(arr, rekeyed);
    setEditKey((k) => (k ? keyMap.get(k) ?? k : k));
    setExpandedKeys((prev) => new Set(Array.from(prev, (k) => keyMap.get(k) ?? k)));

    setSelectedDetail((prev) => {
      if (!prev) return prev;
      return { ...prev, children: isTop ? rekeyed : replaceChildren(prev.children || [], parentKey, rekeyed) };
    });
    setSelectedItems((prevItems) => replaceChildren(prevItems, parentKey, rekeyed));
  };

  const toggleExpand = (key: string) => {
    setExpandedKeys((prev) => {
      const newKeys = new Set(prev);
      newKeys.has(key) ? newKeys.delete(key) : newKeys.add(key);
      return newKeys;
    });
  };

  const renderNewsList = (newsList: WorshipOrderItem[], depth = 0) => {
    return newsList.map((news, i) => {
      const hue = 215;
      const saturation = depth === 0 ? 55 : 40;
      const lightness = depth === 0 ? 30 : Math.min(85, 45 + depth * 15);
      const backgroundColor = `hsl(${hue}, ${saturation}%, ${lightness}%)`;
      const depthLabel = depth === 0 ? "▪ " : "└ ";

      return (
        <div
          key={news.key}
          className={`depth-${depth}`}
          style={{
            boxShadow: !depth ? "2px 3px rgba(0, 0, 0, 0.1)" : "none",
            border: !depth ? "1px solid #e5e5e5" : "none",
            margin: !depth ? "6px 0" : undefined,
            marginTop: depth > 0 ? "6px" : undefined,
            borderRadius: "8px",
            paddingLeft: depth > 0 ? `${depth * 24}px` : undefined,
          }}>
          {news.title !== "-" && (
            <span
              className="inline-flex items-center gap-1.5 rounded-lg cursor-pointer"
              onClick={() => setEditKey((k) => (k === news.key ? null : news.key))}
              draggable
              onDragStart={(e) => { e.stopPropagation(); setDragKey(news.key); }}
              onDragOver={(e) => {
                // 같은 묶음 안의 항목 위에서만 놓을 수 있다
                if (!dragKey || dragKey === news.key || parentOf(dragKey) !== parentOf(news.key)) return;
                e.preventDefault();
                e.stopPropagation();
                setOverKey(news.key);
              }}
              onDragLeave={() => setOverKey((k) => (k === news.key ? null : k))}
              onDrop={(e) => {
                e.preventDefault();
                e.stopPropagation();
                if (dragKey) moveSibling(dragKey, news.key);
                setDragKey(null);
                setOverKey(null);
              }}
              onDragEnd={() => { setDragKey(null); setOverKey(null); }}
              style={{
                opacity: dragKey === news.key ? 0.4 : 1,
                outline: overKey === news.key ? "2px solid #4a9eff" : "none",
                backgroundColor,
                color: lightness > 60 ? "#000" : "#fff",
                padding: "4px 10px",
                borderRadius: "8px",
                fontSize: depth === 0 ? "14px" : "13px",
              }}>
              <span className="cursor-grab opacity-50 text-xs" title="끌어서 순서 바꾸기">⠿</span>
              {depthLabel}{news.title}
              <button
                className="flex items-center justify-center bg-transparent border-none cursor-pointer transition-colors ml-1 flex-shrink-0 rounded-full hover:bg-white/10 p-0.5"
                onClick={(e) => {
                  e.stopPropagation();
                  setConfirmDelete({ key: news.key, title: news.title });
                }}>
                <span className="w-4 h-4 flex items-center justify-center rounded-full bg-white/20 text-white text-[9px] font-black pointer-events-none">×</span>
              </button>
            </span>
          )}

          {news.children && (
            <button
              className="text-electric-blue hover:text-secondary transition-colors text-lg px-1 border-none bg-transparent cursor-pointer"
              onClick={(e) => {
                e.stopPropagation();
                toggleExpand(news.key);
              }}>
              {expandedKeys.has(news.key) ? "▼" : "◀"}
            </button>
          )}

          {i === newsList.length - 1 && (
            <span
              className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg cursor-pointer border border-dashed border-pro-border text-pro-text-muted text-sm ml-1"
              style={{ backgroundColor: "transparent" }}
              onClick={(e) => {
                e.stopPropagation();
                handleModifyChild("ADD", news.key);
              }}>
              <button
                className="w-4 h-4 flex items-center justify-center rounded-full bg-pro-elevated text-pro-text text-[10px] font-black hover:bg-pro-hover transition-colors"
                onClick={(e) => {
                  e.stopPropagation();
                  handleModifyChild("ADD", news.key);
                }}>
                +
              </button>
              추가
            </span>
          )}

          {editKey === news.key && news.title !== "-" && (
            <div className="news-editor flex flex-col gap-1.5 mt-2 mb-1 p-2.5 rounded-lg border border-pro-border bg-pro-elevated" onClick={(e) => e.stopPropagation()}>
              <input
                type="text"
                autoFocus
                value={news.title}
                placeholder="제목"
                onFocus={(e) => { if (e.target.value === NEW_TITLE) e.target.select(); }}
                onChange={(e) => updateField(news.key, { title: e.target.value })}
                // 제목이 비거나 "-" 이면 주보·화면에서 항목이 빠지므로 기본 제목으로 되돌린다
                onBlur={(e) => { const t = e.target.value.trim(); if (!t || t === "-") updateField(news.key, { title: NEW_TITLE }); }}
                className="w-full px-2.5 py-1.5 border border-pro-border rounded-md text-sm font-semibold bg-pro-surface text-pro-text focus:outline-none focus:border-electric-blue"
              />
              <textarea
                value={news.obj}
                placeholder="내용 (묶음 제목으로만 쓸 때는 비워 두세요)"
                onChange={(e) => updateField(news.key, { obj: e.target.value })}
                className="w-full px-2.5 py-1.5 border border-pro-border rounded-md text-sm bg-pro-surface text-pro-text resize-y min-h-[64px] focus:outline-none focus:border-electric-blue"
              />
            </div>
          )}

          {news.children && expandedKeys.has(news.key) && (
            <div className="pl-6 mt-1">{renderNewsList(news.children, depth + 1)}</div>
          )}
        </div>
      );
    });
  };

  return (
    <>
      <div className="flex flex-col gap-3">
        {selectedDetail?.children && renderNewsList(selectedDetail.children)}
      </div>

      <ConfirmModal
        open={confirmDelete !== null}
        message={`'${confirmDelete?.title}' 소식을 삭제하시겠습니까?`}
        confirmLabel="삭제"
        danger
        onConfirm={() => {
          if (confirmDelete) handleModifyChild("DELETE", confirmDelete.key);
          setConfirmDelete(null);
        }}
        onCancel={() => setConfirmDelete(null)}
      />
    </>
  );
};

export default ChurchNews;
