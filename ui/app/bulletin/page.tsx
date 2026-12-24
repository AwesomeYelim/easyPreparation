"use client";

import { WorshipOrder } from "./components/WorshipOrder";
import SelectedOrder from "./components/SelectedOrder";
import Detail from "./components/Detail";
import TemplateSelector from "./components/TemplateSelector";
import { useState, useEffect, useRef } from "react";
import { WorshipType, userInfoState, worshipOrderState, displayPanelOpenState } from "@/recoilState";
import { WorshipOrderItem } from "@/types";
import { apiClient, openDisplayWindow } from "@/lib/apiClient";
import toast from "react-hot-toast";
import { useRecoilState, useRecoilValue, useSetRecoilState } from "recoil";
import { ResultPart } from "./components/ResultPage";
import { useWS } from "@/components/WebSocketProvider";

const EMPTY_ORDER: WorshipOrderItem[] = [];

export default function Bulletin() {
  const [selectedWorshipType, setSelectedWorshipTypeRaw] = useState<WorshipType>(() => {
    if (typeof window !== "undefined") {
      return (localStorage.getItem("ep_selected_worship_type") as WorshipType) || "main_worship";
    }
    return "main_worship";
  });
  const setSelectedWorshipType = (type: WorshipType) => {
    setSelectedWorshipTypeRaw(type);
    if (typeof window !== "undefined") {
      localStorage.setItem("ep_selected_worship_type", type);
    }
  };
  const [worshipOrder, setWorshipOrder] = useRecoilState(worshipOrderState);
  // 브라우저에 저장돼 있던 예전 값에는 나중에 생긴 예배 종류(기념 예배) 칸이 없다 → 빈 순서로 본다
  const selectedInfo = worshipOrder[selectedWorshipType] ?? EMPTY_ORDER;
  const setSelectedInfo: React.Dispatch<React.SetStateAction<WorshipOrderItem[]>> = (updater) => {
    setWorshipOrder((prev) => ({
      ...prev,
      [selectedWorshipType]: typeof updater === "function" ? updater(prev[selectedWorshipType] ?? EMPTY_ORDER) : updater,
    }));
  };
  const userInfo = useRecoilValue(userInfoState);
  const { subscribe } = useWS();
  const setDisplayPanelOpen = useSetRecoilState(displayPanelOpenState);

  const [loading, setLoading] = useState(false);
  const [currentPdfType, setCurrentPdfType] = useState<string>("presentation");
  const [wsMessage, setWsMessage] = useState("");
  const [wsLogs, setWsLogs] = useState<string[]>([]);
  const [displayLoading, setDisplayLoading] = useState(false);
  const [displayProgress, setDisplayProgress] = useState("");
  const msgQueueRef = useRef<string[]>([]);
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const lastMsgRef = useRef("");
  const processingRef = useRef(false);

  const flushQueue = () => {
    if (timerRef.current) return;
    timerRef.current = setInterval(() => {
      const next = msgQueueRef.current.shift();
      if (!next) {
        clearInterval(timerRef.current!);
        timerRef.current = null;
        return;
      }
      setWsMessage(next);
      setWsLogs((prev) => [...prev.slice(-9), next]);
    }, 400);
  };

  const enqueueMsg = (msg: string) => {
    if (!msg || msg === lastMsgRef.current) return;
    lastMsgRef.current = msg;
    msgQueueRef.current.push(msg);
    flushQueue();
  };

  // 예배 순서 API에서 로드 — 항상 서버 데이터와 동기화
  // 예배 타입 변경 또는 마운트 시 항상 서버에서 로드 (서버가 source of truth)
  const loadedTypeRef = useRef<string | null>(null); // 서버 로드가 끝난 예배 타입 — 끝나기 전에는 자동 저장하지 않는다
  const lastSavedRef = useRef(""); // 마지막으로 서버와 같았던 내용 (같은 내용을 다시 저장하지 않게)
  useEffect(() => {
    loadedTypeRef.current = null;
    apiClient.getWorshipOrder(selectedWorshipType).then((data) => {
      if (Array.isArray(data) && data.length > 0) {
        lastSavedRef.current = JSON.stringify(processSelectedInfo(data));
        setWorshipOrder((prev) => ({ ...prev, [selectedWorshipType]: data }));
      } else {
        lastSavedRef.current = "";
      }
      loadedTypeRef.current = selectedWorshipType;
    }).catch((err) => console.error("예배 순서 로드 실패:", err)); // 로드 실패 시에는 자동 저장도 막힌 채로 둔다
  }, [selectedWorshipType]);

  // 편집하면 저장본(config)에 자동 저장 — 저장 버튼이 없어서 탭을 옮기면 편집이 사라지던 것 방지.
  // 프로젝터에 떠 있는 순서는 "프로젝터에 보내기"를 눌러야만 바뀐다.
  useEffect(() => {
    if (loadedTypeRef.current !== selectedWorshipType) return;
    const items = processSelectedInfo(selectedInfo ?? []);
    if (items.length === 0) return; // 빈 순서는 저장하지 않는다
    const json = JSON.stringify(items);
    if (json === lastSavedRef.current) return;
    const type = selectedWorshipType;
    const timer = setTimeout(() => {
      apiClient.saveWorshipOrder(type, items, true)
        .then((res) => { if (res.ok) lastSavedRef.current = json; })
        .catch(() => {});
    }, 800);
    return () => clearTimeout(timer);
  }, [selectedInfo, selectedWorshipType]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const ignored = new Set(["navigate", "order", "keepalive", "position"]);

    return subscribe((message) => {
      if (message.type === "display_loading") {
        if (message.done) {
          setDisplayLoading(false);
          setDisplayProgress("");
        } else {
          setDisplayProgress(message.message || "");
        }
        return;
      }

      if (message.type === "done") {
        if (!processingRef.current) return; // done 중복 처리 방지 (StrictMode 이중 WS 구독)
        processingRef.current = false;
        msgQueueRef.current = [];
        if (timerRef.current) { clearInterval(timerRef.current); timerRef.current = null; }
        if (message.fileName) downloadZip(message.fileName);
        setWsMessage("Success !!");
        setWsLogs([]);
        setLoading(false);
      } else if (message.type === "progress" && message.code === -1 && processingRef.current) {
        // 생성 실패 — 서버는 "done" 을 보내지 않으므로 여기서 풀어 주지 않으면 버튼이 계속 잠긴다
        processingRef.current = false;
        msgQueueRef.current = [];
        if (timerRef.current) { clearInterval(timerRef.current); timerRef.current = null; }
        setWsMessage("");
        setWsLogs([]);
        setLoading(false);
        toast.error(message.message || "PDF 생성에 실패했습니다.");
      } else if (!ignored.has(message.type)) {
        enqueueMsg(message.message || "");
      }
    });
  }, [subscribe]);

  const downloadZip = async (fileName: string) => {
    try {
      await apiClient.downloadFile(fileName);
      toast.success("다운로드 폴더에 저장되었습니다.");
    } catch (e) {
      const msg = e instanceof Error && e.message.includes("주보를 생성")
        ? e.message
        : "다운로드 중 오류가 발생했습니다.";
      toast.error(msg);
    }
  };

  // 확인 창 없이 바로 보낸다 (사용자 12-13). Display 창은 OBS 소스 등 Display 화면이 하나도 안 붙어 있을 때만 열린다 (서버가 판단)
  const sendToDisplay = async () => {
    const processedInfo = processSelectedInfo(selectedInfo);
    if (processedInfo.length === 0) {
      toast.error("예배 순서가 비어 있습니다. 먼저 순서를 불러오세요.");
      setDisplayPanelOpen(true);
      return;
    }
    await doSendToDisplay(processedInfo);
  };

  // Ctrl+Enter(맥은 Cmd+Enter) — 프로젝터에 보내기. 입력칸 안에서도 동작한다 (Enter 단독과 겹치지 않음)
  const sendRef = useRef(sendToDisplay);
  sendRef.current = sendToDisplay;
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) {
        e.preventDefault();
        if (e.repeat || document.querySelector("[data-modal]")) return; // 키 누르고 있기·모달(문제 신고 등) 위에서는 보내지 않는다
        sendRef.current();
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, []);

  const doSendToDisplay = async (processedInfo: WorshipOrderItem[]) => {
    if (displayLoading) return; // 전송 중 연타 방지
    setDisplayPanelOpen(true);
    openDisplayWindow();
    try {
      setDisplayLoading(true);
      setDisplayProgress("예배 순서 전송 중...");
      await apiClient.saveWorshipOrder(selectedWorshipType, processedInfo);
      const res = await apiClient.startDisplay(processedInfo, userInfo.english_name, userInfo.email, false, selectedWorshipType);
      if (!res.ok) throw new Error("Display 전송 실패");
    } catch (error) {
      console.error("Display 전송 에러:", error);
      toast.error("Display 전송 중 오류가 발생했습니다.");
    } finally {
      setDisplayLoading(false);
      setDisplayProgress("");
    }
  };

  const removeEmptyNodes = (items: WorshipOrderItem[]): WorshipOrderItem[] => {
    return items
      .map((item) => {
        if (item.children) {
          item = { ...item, children: removeEmptyNodes(item.children) };
        }
        return item;
      })
      .filter((item) => {
        const isKeyEndsWithZero = item.key.endsWith(".0");
        const isTitleDash = item.title === "-";
        return !(isKeyEndsWithZero && isTitleDash);
      });
  };

  const processSelectedInfo = (
    data: WorshipOrderItem[]
  ): WorshipOrderItem[] => {
    return data
      .filter((item) => item.title !== "말씀내용")
      .map((item) => {
        if (item.title === "교회소식" && item.children) {
          return {
            ...item,
            children: removeEmptyNodes(item.children),
          };
        }
        return item;
      });
  };

  const sendDataToGoServer = async () => {
    // 빈 순서로 저장하면 서버 저장본(config)이 비워진다 — 저장 전에 막는다
    if (processSelectedInfo(selectedInfo).length === 0) {
      toast.error("예배 순서가 비어 있습니다. 먼저 순서를 불러오세요.");
      return;
    }
    try {
      setLoading(true);
      setCurrentPdfType("presentation");
      processingRef.current = true;
      setWsMessage("");
      setWsLogs([]);

      const processedInfo = processSelectedInfo(selectedInfo);

      const saverRes = await apiClient.saveWorshipOrder(selectedWorshipType, processedInfo);
      if (!saverRes.ok) throw new Error("저장 실패");

      const response = await apiClient.submitBulletin({
        mark: userInfo.english_name,
        targetInfo: processedInfo,
        target: selectedWorshipType,
        email: userInfo.email,
      });

      if (!response.ok) throw new Error("서버 응답 실패");

      toast.success("서버로 데이터 전송 성공!");
    } catch (error) {
      console.error("서버 전송 중 오류 발생:", error);
      toast.error("서버 전송 실패");
      processingRef.current = false;
      setLoading(false);
    }
  };

  const worshipTypeLabels: Record<WorshipType, string> = {
    main_worship: "주일예배",
    after_worship: "오후예배",
    wed_worship: "수요예배",
    fri_worship: "금요예배",
    special_worship: "기념 예배",
  };

  return (
    <div className="flex flex-col w-full min-h-full">
      {/* 상단 헤더 */}
      <div className="flex items-center justify-between mb-4 flex-wrap gap-3">
        <h1 className="text-xl font-black tracking-tight text-pro-text">Worship Sequence</h1>
        <div className="flex items-center gap-2 flex-wrap">
          {/* 예배 타입 드롭다운 */}
          <select
            value={selectedWorshipType}
            onChange={(e) => setSelectedWorshipType(e.target.value as WorshipType)}
            className="bg-pro-surface text-pro-text font-semibold text-sm px-4 h-9 border border-pro-border rounded-lg cursor-pointer transition-all hover:border-electric-blue focus:outline-none focus:border-electric-blue focus:ring-2 focus:ring-electric-blue/20 flex-shrink-0"
          >
            <option value="main_worship">주일예배</option>
            <option value="after_worship">오후예배</option>
            <option value="wed_worship">수요예배</option>
            <option value="fri_worship">금요예배</option>
            <option value="special_worship">기념 예배</option>
          </select>

          {/* 주보 시안 선택 드롭다운 */}
          <TemplateSelector worshipType={selectedWorshipType} />

          {/* PDF + 프로젝터 버튼 — 모바일에서 한 줄 공유 */}
          <div className="flex items-center gap-2 w-full sm:w-auto">
            <button
              onClick={() => sendDataToGoServer()}
              disabled={loading}
              title="주보 PDF와 예배 PDF를 함께 생성하여 다운로드합니다"
              className="flex items-center gap-2 bg-pro-surface text-pro-text px-3 sm:px-4 h-9 rounded-lg font-bold text-sm border border-pro-border hover:bg-pro-hover transition-all whitespace-nowrap disabled:opacity-50 disabled:cursor-default"
            >
              <svg width="14" height="14" viewBox="0 0 16 16" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M8 2V10M8 10L5 7M8 10L11 7M3 13H13" stroke="#3B82F6" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
              </svg>
              PDF 다운로드
            </button>
            <button
              onClick={sendToDisplay}
              title="예배 순서를 프로젝터 화면에 전송합니다 (Ctrl+Enter)"
              className="flex items-center gap-2 bg-electric-blue text-white px-3 sm:px-5 h-9 rounded-lg font-bold text-sm shadow-sm shadow-electric-blue/30 hover:bg-secondary transition-all active:scale-[0.98] whitespace-nowrap flex-1 sm:flex-none justify-center"
            >
              <svg width="16" height="16" viewBox="0 0 16 16" fill="none" xmlns="http://www.w3.org/2000/svg" className="hidden sm:block flex-shrink-0">
                <path d="M2 3H14V11H2V3Z" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
                <path d="M5 14H11M8 11V14" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
              </svg>
              프로젝터에 보내기
            </button>
          </div>
        </div>
      </div>

      {/* 진행 상황 표시 바 (오버레이 없이 인라인으로) */}
      {loading && (
        <div className="flex items-center gap-3 mb-4 px-4 py-2.5 bg-pro-surface border border-pro-border rounded-lg text-sm">
          <div className="w-4 h-4 border-2 border-white/20 border-t-electric-blue rounded-full animate-spin flex-shrink-0" />
          <span className="text-pro-text font-medium truncate flex-1">
            {wsMessage || "PDF 생성 중..."}
          </span>
          {wsLogs.length > 0 && (
            <span className="text-pro-text-muted text-xs font-mono hidden sm:block">
              {wsLogs[wsLogs.length - 1]}
            </span>
          )}
        </div>
      )}

      {/* 메인 콘텐츠 그리드 */}
      <div className="flex flex-col xl:flex-row gap-6 w-full min-h-0">
        {/* 편집 영역 */}
        <div className="flex flex-col gap-5 flex-1 min-w-0">
          <WorshipOrder
            selectedItems={selectedInfo}
            setSelectedItems={setSelectedInfo}
          />
          <SelectedOrder
            selectedItems={selectedInfo}
            setSelectedItems={setSelectedInfo}
          />
          {/* 편집 칸 높이는 항목마다 다르다. 짧은 항목을 고를 때 페이지가 줄어 스크롤이 튀지 않게 아래 공간을 잡아 둔다(상자 자체는 내용만큼만) */}
          <div className="min-h-[85vh]">
            <Detail setSelectedItems={setSelectedInfo} />
          </div>
        </div>
        {/* 예배 순서 결과 */}
        <div className="xl:w-80 xl:flex-shrink-0">
          <ResultPart selectedItems={selectedInfo} />
        </div>
      </div>
    </div>
  );
}
