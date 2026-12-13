import { useEffect, useMemo, useRef, useState, useSyncExternalStore, type FormEvent } from "react"
import { Link, useBlocker } from "react-router"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import type { AuthSession } from "../session/auth-session"
import { skillLevels, trimSkillText, type SkillLevel } from "../skills/skill-requests-api"
import { taskStatuses, type StructureQuery } from "../projects/structure-api"
import {
  createAssignmentApi,
  type AssignmentCandidate,
  type AssignmentLoad,
  type CandidateQuery,
} from "./assignment-api"
import { createAssignmentResource, type AssignmentResource } from "./assignment-resource"

const control = "mt-2 w-full min-w-0 rounded-md border border-border bg-white px-3 py-2.5 text-sm"
export function ServerAssignments({
  session,
  projectId,
  onDirtyChange,
  onAccessDenied,
}: {
  session: AuthSession
  projectId: number
  onDirtyChange?: (dirty: boolean) => void
  onAccessDenied?: () => void
}) {
  const accessDenied = useRef(onAccessDenied)
  useEffect(() => {
    accessDenied.current = onAccessDenied
  }, [onAccessDenied])
  const resource = useMemo(
    () =>
      createAssignmentResource(createAssignmentApi(), session, projectId, {
        onAccessDenied: () => accessDenied.current?.(),
      }),
    [session, projectId],
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const sessionState = useSyncExternalStore(session.subscribe, session.getSnapshot)
  const [summaryOpen, setSummaryOpen] = useState(false)
  const [retryOpen, setRetryOpen] = useState(false)
  const [discardOpen, setDiscardOpen] = useState(false)
  const summaryTrigger = useRef<HTMLButtonElement>(null)
  const retryTrigger = useRef<HTMLButtonElement>(null)
  const discardTrigger = useRef<HTMLButtonElement>(null)
  const heading = useRef<HTMLHeadingElement>(null)
  const dirtyCallback = useRef(onDirtyChange)
  useEffect(() => {
    dirtyCallback.current = onDirtyChange
  }, [onDirtyChange])
  const dirty = state.selections.length > 0
  const backFocus = useRef<HTMLElement | null>(null)
  const blocker = useBlocker(({ currentLocation, nextLocation, historyAction }) => {
    const current = resource.getSnapshot()
    const leaving =
      currentLocation.pathname !== nextLocation.pathname ||
      currentLocation.search !== nextLocation.search ||
      currentLocation.hash !== nextLocation.hash
    if (historyAction !== "POP" || !leaving || current.denied || current.selections.length === 0)
      return false
    if (document.activeElement instanceof HTMLElement) backFocus.current = document.activeElement
    return true
  })
  useEffect(() => {
    if (blocker.state !== "blocked") return
    setSummaryOpen(false)
    setRetryOpen(false)
    setDiscardOpen(false)
    if (!dirty || state.denied) blocker.reset()
  }, [blocker, dirty, state.denied])
  useEffect(() => {
    dirtyCallback.current?.(dirty)
    return () => dirtyCallback.current?.(false)
  }, [dirty])
  useEffect(() => {
    const disconnect = resource.connect()
    void resource.load()
    function refresh() {
      if (!resource.getSnapshot().busy) void resource.load()
    }
    window.addEventListener("focus", refresh)
    window.addEventListener("pageshow", refresh)
    return () => {
      window.removeEventListener("focus", refresh)
      window.removeEventListener("pageshow", refresh)
      disconnect()
    }
  }, [resource])
  useEffect(() => {
    if (!dirty) return
    function beforeUnload(event: BeforeUnloadEvent) {
      event.preventDefault()
    }
    window.addEventListener("beforeunload", beforeUnload)
    return () => window.removeEventListener("beforeunload", beforeUnload)
  }, [dirty])
  const locked = state.busy || sessionState.busy || state.unknown || state.blocked
  const active = state.selections.find((row) => row.context.spec.task_id === state.activeTaskId)
  let hasMissingReason = false
  for (const row of state.selections)
    if (row.candidate?.requires_override && !trimSkillText(row.reason)) hasMissingReason = true
  if (state.denied)
    return (
      <section className="rounded-lg border border-border bg-white p-6">
        <h1 ref={heading} tabIndex={-1} className="text-2xl font-semibold">
          Phân công công việc
        </h1>
        <p role="alert" className="mt-4">
          {state.message}
        </p>
        <Link className="mt-4 inline-block underline" to="/projects">
          Về danh sách dự án
        </Link>
      </section>
    )
  if (!state.project)
    return (
      <section className="space-y-4 rounded-lg border border-border bg-white p-6">
        <h1 ref={heading} tabIndex={-1} className="text-2xl font-semibold">
          Phân công công việc
        </h1>
        <p role="status">{state.message || "Đang kiểm tra dự án và quyền phân công…"}</p>
        {state.phase === "error" && (
          <Button variant="outline" onClick={() => void resource.load()}>
            Tải lại
          </Button>
        )}
      </section>
    )
  return (
    <section className="min-w-0 space-y-6">
      <Link to={`/projects/${projectId}`} className="text-sm text-primary underline">
        Thông tin dự án
      </Link>
      <header className="space-y-2">
        <p className="font-mono text-xs text-muted-foreground">{state.project.project_code}</p>
        <h1 ref={heading} tabIndex={-1} className="text-2xl font-semibold">
          Phân công · {state.project.project_name}
        </h1>
        <p className="max-w-3xl text-sm leading-6 text-muted-foreground">
          Chọn công việc, đối chiếu người nhận và xem tải của toàn bộ nháp trước khi xác nhận. Mỗi
          đợt tối đa 20 công việc; chưa có gợi ý hoặc xếp hạng tự động.
        </p>
      </header>
      {state.message && (
        <p role="alert" className="rounded-lg border border-border bg-white p-4 text-sm leading-6">
          {state.message}
        </p>
      )}
      {state.errors.length > 0 && (
        <ul className="list-disc space-y-1 pl-5 text-sm" aria-label="Công việc cần kiểm tra">
          {state.errors.map((row) => (
            <li key={row.index}>
              Dòng {row.index + 1}, công việc #{row.task_id}: cần kiểm tra lại lựa chọn trước khi
              giao.
            </li>
          ))}
        </ul>
      )}
      {state.unknown && (
        <section
          className="space-y-3 rounded-lg border border-warning/40 bg-white p-4"
          aria-label="Đối soát phân công"
        >
          <h2 className="font-semibold">Chưa xác định được kết quả</h2>
          <p className="text-sm leading-6">
            Giữ màn hình này để đối soát. Không thấy kết quả khi kiểm tra chưa có nghĩa đã thất bại.
            Tải lại trang hoặc đăng xuất làm mất thông tin đối soát của lần gửi này.
          </p>
          <div className="flex flex-wrap gap-2">
            <Button
              disabled={state.busy || sessionState.busy}
              onClick={() => void resource.lookup()}
            >
              Kiểm tra kết quả
            </Button>
            <Button
              variant="outline"
              ref={retryTrigger}
              disabled={state.busy || sessionState.busy || state.expired}
              onClick={() => setRetryOpen(true)}
            >
              Gửi lại cùng yêu cầu
            </Button>
          </div>
          {state.expired && (
            <p className="text-sm">
              Đã hết thời hạn gửi lại. Cần đối soát công việc và lịch sử có quyền trước khi tạo ý
              định phân công mới.
            </p>
          )}
        </section>
      )}
      {state.result && (
        <section
          className="space-y-3 rounded-lg border border-success/40 bg-white p-4"
          aria-label="Kết quả đã xác nhận"
        >
          <h2 className="font-semibold">Kết quả phân công đã lưu</h2>
          <p className="text-sm">
            Thời điểm lưu: {new Date(state.result.committed_at).toLocaleString("vi-VN")}. Đây là kết
            quả của lần gửi, không thay trạng thái hiện hành.
          </p>
          <ul className="space-y-1 text-sm">
            {state.result.items.map((row) => (
              <li key={row.assignment_id}>
                Phân công #{row.assignment_id} · công việc #{row.task_id} · nhân viên #
                {row.employee_id}
              </li>
            ))}
          </ul>
        </section>
      )}
      <section
        className="min-w-0 space-y-4 rounded-lg border border-border bg-white p-4 sm:p-5"
        aria-label="Chọn công việc"
      >
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-lg font-semibold">1. Chọn công việc</h2>
          <span className="text-sm font-medium">Đã chọn {state.selections.length}/20</span>
        </div>
        <TaskFilter
          resource={resource}
          locked={locked}
          navigatingBack={blocker.state === "blocked"}
        />
        <div className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            disabled={locked || state.phase !== "ready"}
            onClick={() =>
              resource.selectTasks(
                state.tasks
                  .filter((row) => state.contexts[row.task_id]?.can_assign)
                  .map((row) => row.task_id),
              )
            }
          >
            Chọn tất cả đủ điều kiện trên trang này
          </Button>
          <Button
            variant="ghost"
            disabled={state.busy || sessionState.busy}
            onClick={() => void resource.loadTasks()}
          >
            Tải lại danh sách
          </Button>
        </div>
        {state.phase === "loading" && (
          <p role="status" className="text-sm">
            Đang tải công việc và điều kiện phân công…
          </p>
        )}
        {state.phase === "error" && (
          <p className="text-sm">
            Chưa tải được danh sách. Các lựa chọn trong nháp vẫn được giữ nguyên.
          </p>
        )}
        {state.phase === "ready" && state.tasks.length === 0 && (
          <p className="text-sm text-muted-foreground">Không có công việc phù hợp bộ lọc.</p>
        )}
        {state.tasks.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[560px] text-left text-sm">
              <thead>
                <tr className="border-b border-border">
                  <th className="p-3">Chọn</th>
                  <th className="p-3">Công việc / nhóm</th>
                  <th className="p-3">Ước lượng</th>
                  <th className="p-3">Trạng thái</th>
                </tr>
              </thead>
              <tbody>
                {state.tasks.map((task) => {
                  const context = state.contexts[task.task_id]
                  const selected = state.selections.some(
                    (row) => row.context.spec.task_id === task.task_id,
                  )
                  let reason = ""
                  if (context?.blocked_reason === "TASK_ALREADY_ASSIGNED")
                    reason = "Đã có người nhận"
                  else if (context?.blocked_reason === "SPEC_FROZEN") reason = "Đặc tả đã khóa"
                  else if (context && !context.can_assign) reason = "Chưa đủ điều kiện giao"
                  return (
                    <tr key={task.task_id} className="border-b border-border/60">
                      <td className="p-3">
                        <input
                          type="checkbox"
                          aria-label={`Chọn ${task.task_code}`}
                          checked={selected}
                          disabled={locked || !context?.can_assign}
                          onChange={() => {
                            if (selected) resource.removeTask(task.task_id)
                            else resource.selectTasks([task.task_id])
                          }}
                        />
                      </td>
                      <td className="p-3">
                        <span className="font-mono text-xs">{task.task_code}</span>
                        <p className="mt-1 font-medium">{task.task_name}</p>
                        <p className="mt-1 text-xs text-muted-foreground">{task.group_name}</p>
                      </td>
                      <td className="p-3">{task.estimate_hours} giờ</td>
                      <td className="p-3">
                        {taskStatuses[task.status as keyof typeof taskStatuses]}
                        {reason && <p className="mt-1 text-xs text-muted-foreground">{reason}</p>}
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
        <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
          <span>
            Trang {state.taskQuery.page} · {state.total} công việc
          </span>
          <div className="flex gap-2">
            <Button
              variant="outline"
              disabled={state.taskQuery.page === 1 || state.phase === "loading" || state.busy}
              onClick={() => resource.setTaskPage(state.taskQuery.page - 1)}
            >
              Trang trước
            </Button>
            <Button
              variant="outline"
              disabled={
                state.taskQuery.page * state.taskQuery.pageSize >= state.total ||
                state.phase === "loading" ||
                state.busy
              }
              onClick={() => resource.setTaskPage(state.taskQuery.page + 1)}
            >
              Trang sau
            </Button>
          </div>
        </div>
      </section>
      {state.selections.length > 0 && (
        <section className="min-w-0 space-y-4" aria-label="Nháp phân công">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h2 className="text-lg font-semibold">2. Chọn người cho từng công việc</h2>
            <Button
              variant="outline"
              ref={discardTrigger}
              disabled={state.busy || state.unknown || state.expired}
              onClick={() => setDiscardOpen(true)}
            >
              Bỏ nháp và tải lại
            </Button>
          </div>
          <p className="text-sm text-muted-foreground">
            Lựa chọn được giữ khi chuyển trang; có thể chọn một người cho nhiều công việc. Dữ liệu
            nền trong nháp chỉ thay khi chủ động bỏ và tải lại.
          </p>
          <div className="grid min-w-0 gap-4 lg:grid-cols-[260px_minmax(0,1fr)]">
            <aside
              className="space-y-2 rounded-lg border border-border bg-white p-3"
              aria-label="Công việc trong nháp"
            >
              {state.selections.map((row) => {
                const task = row.context.spec
                let label = "Chưa chọn người"
                if (row.candidate) label = row.candidate.person.fullname
                return (
                  <div key={task.task_id} className="rounded-md border border-border">
                    <button
                      type="button"
                      className="w-full p-3 text-left text-sm hover:bg-accent"
                      aria-pressed={task.task_id === state.activeTaskId}
                      disabled={state.busy}
                      onClick={() => resource.activateTask(task.task_id)}
                    >
                      <span className="font-mono text-xs text-muted-foreground">
                        {task.task_code}
                      </span>
                      <p className="mt-1 font-medium">{task.task_name}</p>
                      <p className="mt-2 text-xs text-muted-foreground">{label}</p>
                    </button>
                    <Button
                      className="m-1"
                      variant="ghost"
                      size="sm"
                      disabled={locked}
                      onClick={() => resource.removeTask(task.task_id)}
                      aria-label={`Bỏ ${task.task_code}`}
                    >
                      Bỏ khỏi nháp
                    </Button>
                  </div>
                )
              })}
            </aside>
            <div className="min-w-0 rounded-lg border border-border bg-white p-4 sm:p-5">
              {!active && (
                <p className="text-sm text-muted-foreground">
                  Chọn một công việc trong nháp để đối chiếu người nhận.
                </p>
              )}
              {active && (
                <>
                  <h3 className="font-semibold">
                    {active.context.spec.task_code} · {active.context.spec.task_name}
                  </h3>
                  <p className="mt-2 whitespace-pre-wrap text-sm">
                    {active.context.spec.description}
                  </p>
                  <p className="mt-2 text-sm">
                    <strong>Tiêu chí nghiệm thu:</strong> {active.context.spec.acceptance_criteria}
                  </p>
                  <p className="mt-2 text-sm">
                    <strong>Ước lượng:</strong> {active.context.spec.estimate_hours} giờ
                  </p>
                  <ul className="mt-3 list-disc space-y-1 pl-5 text-sm">
                    {active.context.spec.requirements.map((row) => {
                      let required = "Tham khảo"
                      if (row.is_mandatory) required = "Bắt buộc"
                      return (
                        <li key={row.skill_id}>
                          {row.skill_name} · {skillLevels[row.required_level]} · trọng số{" "}
                          {row.weight} · {required}
                        </li>
                      )
                    })}
                  </ul>
                  <CandidateFilter
                    key={active.context.spec.task_id}
                    resource={resource}
                    locked={locked}
                  />
                  {state.selectedCandidateMessage && (
                    <p role="alert" className="mt-4 text-sm">
                      {state.selectedCandidateMessage}
                    </p>
                  )}
                  {state.candidateMessage && (
                    <p role="alert" className="mt-4 text-sm">
                      {state.candidateMessage}
                    </p>
                  )}
                  {state.candidatesLoading && (
                    <p role="status" className="mt-4 text-sm">
                      Đang tải người phù hợp bộ lọc…
                    </p>
                  )}
                  {!state.candidatesLoading && state.candidates?.items.length === 0 && (
                    <p className="mt-4 text-sm">Không có người phù hợp bộ lọc.</p>
                  )}
                  <div className="mt-4 space-y-3">
                    {state.candidates?.items.map((candidate) => (
                      <CandidateCard
                        key={candidate.person.employee_id}
                        candidate={candidate}
                        selected={
                          candidate.person.employee_id === active.candidate?.person.employee_id
                        }
                        locked={locked}
                        onChoose={() => resource.chooseCandidate(candidate)}
                      />
                    ))}
                  </div>
                  {state.candidates && (
                    <div className="mt-4 flex flex-wrap items-center justify-between gap-2 text-sm">
                      <span>
                        Trang {state.candidateQuery.page} · {state.candidates.total} người
                      </span>
                      <div className="flex gap-2">
                        <Button
                          variant="outline"
                          disabled={
                            state.candidateQuery.page === 1 || state.candidatesLoading || state.busy
                          }
                          onClick={() =>
                            void resource.loadCandidates(active.context.spec.task_id, {
                              ...state.candidateQuery,
                              page: state.candidateQuery.page - 1,
                            })
                          }
                        >
                          Trang trước
                        </Button>
                        <Button
                          variant="outline"
                          disabled={
                            state.candidateQuery.page * state.candidateQuery.pageSize >=
                              state.candidates.total ||
                            state.candidatesLoading ||
                            state.busy
                          }
                          onClick={() =>
                            void resource.loadCandidates(active.context.spec.task_id, {
                              ...state.candidateQuery,
                              page: state.candidateQuery.page + 1,
                            })
                          }
                        >
                          Trang sau
                        </Button>
                      </div>
                    </div>
                  )}
                  {active.candidate && (
                    <div className="mt-5 space-y-3 rounded-lg bg-background p-4">
                      <h4 className="font-semibold">
                        Đang chọn: {active.candidate.person.fullname}
                      </h4>
                      <p className="text-sm">
                        Mã {active.candidate.person.employee_code}. Lựa chọn này được giữ dù người
                        nhận không nằm trên trang ứng viên đang xem.
                      </p>
                      {active.candidate.requires_override && (
                        <p className="text-sm">
                          Người này thiếu hoặc chưa đạt một kỹ năng bắt buộc. Cần lý do ngoại lệ cho
                          riêng công việc này.
                        </p>
                      )}
                      <label className="block text-sm font-medium">
                        Lý do ngoại lệ
                        <textarea
                          className={control}
                          rows={3}
                          value={active.reason}
                          disabled={locked}
                          onChange={(event) =>
                            resource.setReason(active.context.spec.task_id, event.target.value)
                          }
                        />
                      </label>
                      <p className="text-xs text-muted-foreground">
                        {[...trimSkillText(active.reason)].length}/2000 ký tự sau bỏ khoảng trắng
                        đầu/cuối. Thiếu kỹ năng tham khảo không bắt buộc giải thích.
                      </p>
                    </div>
                  )}
                </>
              )}
            </div>
          </div>
        </section>
      )}
      {state.selections.length > 0 && (
        <section
          className="space-y-4 rounded-lg border border-border bg-white p-4 sm:p-5"
          aria-label="Xem tải và xác nhận"
        >
          <h2 className="text-lg font-semibold">3. Xem tải và xác nhận</h2>
          <p className="text-sm text-muted-foreground">
            Tải là tổng giờ ước lượng của việc còn mở, không phải số giờ rảnh. Xem trước chưa giữ
            chỗ hoặc lưu phân công.
          </p>
          <Button
            disabled={locked || state.selections.some((row) => !row.candidate)}
            onClick={() => void resource.preview()}
          >
            Xem tải sau toàn bộ nháp
          </Button>
          {state.preview && (
            <>
              <Preview resource={resource} />
              <Button
                ref={summaryTrigger}
                disabled={locked || hasMissingReason}
                onClick={() => setSummaryOpen(true)}
              >
                Xác nhận phân công
              </Button>
              {hasMissingReason && (
                <p className="text-sm">
                  Bổ sung lý do ngoại lệ cho từng công việc cần giải thích trước khi xác nhận.
                </p>
              )}
            </>
          )}
        </section>
      )}
      <Dialog
        open={discardOpen && dirty && !state.denied && !state.unknown}
        onOpenChange={setDiscardOpen}
        alert
        title="Bỏ nháp phân công?"
        description="Toàn bộ lựa chọn người nhận và lý do chưa lưu sẽ bị bỏ. Dữ liệu công việc sẽ được tải lại để lập nháp mới."
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (discardTrigger.current?.isConnected) discardTrigger.current.focus()
          else heading.current?.focus()
        }}
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={() => setDiscardOpen(false)}>
            Tiếp tục chỉnh nháp
          </Button>
          <Button
            disabled={state.busy || state.unknown || state.expired}
            onClick={() => {
              resource.discard()
              setDiscardOpen(false)
            }}
          >
            Bỏ nháp và tải lại
          </Button>
        </div>
      </Dialog>
      <Dialog
        open={blocker.state === "blocked" && dirty && !state.denied}
        onOpenChange={(open) => {
          if (!open && blocker.state === "blocked") blocker.reset()
        }}
        alert
        title="Rời màn phân công?"
        description="Các lựa chọn và lý do chưa lưu chỉ được giữ trên màn hình hiện tại."
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (backFocus.current?.isConnected) backFocus.current.focus()
          else heading.current?.focus()
        }}
      >
        {state.busy && (
          <p role="status" className="mb-4 text-sm leading-6">
            Đang xử lý yêu cầu. Hãy chờ phản hồi trước khi rời màn; đóng trình duyệt không chứng
            minh thao tác đã được hủy.
          </p>
        )}
        {state.unknown && (
          <p className="mb-4 text-sm leading-6">
            Kết quả phân công chưa được xác định. Rời màn sẽ mất thông tin dùng để kiểm tra và gửi
            lại đúng yêu cầu này; trạng thái công việc sau đó không tự chứng minh lần gửi đã thành
            công.
          </p>
        )}
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            variant="outline"
            onClick={() => {
              if (blocker.state === "blocked") blocker.reset()
            }}
          >
            Tiếp tục trên màn này
          </Button>
          <Button
            disabled={state.busy || sessionState.busy}
            onClick={() => {
              if (blocker.state === "blocked") blocker.proceed()
            }}
          >
            Bỏ nháp và rời màn
          </Button>
        </div>
      </Dialog>
      <Dialog
        open={summaryOpen && !state.denied && !state.unknown && !!state.preview}
        onOpenChange={(open) => {
          if (!state.busy) setSummaryOpen(open)
        }}
        wide
        title="Xác nhận phân công thủ công"
        description="Toàn bộ các dòng được lưu cùng một lần. Sau lần giao đầu tiên, đặc tả công việc sẽ khóa."
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (summaryTrigger.current) summaryTrigger.current.focus()
          else heading.current?.focus()
        }}
      >
        <ul className="space-y-3">
          {state.selections.map((row) => (
            <li
              key={row.context.spec.task_id}
              className="rounded-md border border-border p-3 text-sm"
            >
              <strong>
                {row.context.spec.task_code} · {row.context.spec.task_name}
              </strong>
              <p className="mt-1">
                Người nhận: {row.candidate?.person.fullname} · {row.candidate?.person.employee_code}
              </p>
              {row.reason && (
                <p className="mt-2 whitespace-pre-wrap">Lý do: {trimSkillText(row.reason)}</p>
              )}
            </li>
          ))}
        </ul>
        <div className="mt-5">
          <Preview resource={resource} />
        </div>
        {state.message && (
          <p role="alert" className="mt-4 text-sm">
            {state.message}
          </p>
        )}
        <div className="mt-5 flex flex-wrap justify-end gap-2">
          <Button variant="outline" disabled={state.busy} onClick={() => setSummaryOpen(false)}>
            Tiếp tục chỉnh nháp
          </Button>
          <Button
            disabled={locked || hasMissingReason}
            onClick={() => {
              void resource.confirm().then(() => setSummaryOpen(false))
            }}
          >
            Xác nhận giao {state.selections.length} công việc
          </Button>
        </div>
      </Dialog>
      <Dialog
        open={retryOpen && state.unknown && !state.denied}
        onOpenChange={setRetryOpen}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (retryTrigger.current) retryTrigger.current.focus()
          else heading.current?.focus()
        }}
        alert
        title="Gửi lại đúng lần phân công đang đối soát?"
        description="Hệ thống sẽ giữ nguyên nội dung và định danh lần gửi trước. Chỉ dùng khi bạn chủ động muốn gửi lại; kết quả kiểm tra chưa thấy không chứng minh lần đầu thất bại."
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={() => setRetryOpen(false)}>
            Tiếp tục đối soát
          </Button>
          <Button
            disabled={state.busy || state.expired}
            onClick={() => {
              setRetryOpen(false)
              void resource.retrySame()
            }}
          >
            Gửi lại cùng yêu cầu
          </Button>
        </div>
      </Dialog>
    </section>
  )
}
function TaskFilter({
  resource,
  locked,
  navigatingBack,
}: {
  resource: AssignmentResource
  locked: boolean
  navigatingBack: boolean
}) {
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [pendingQuery, setPendingQuery] = useState<StructureQuery>()
  const form = useRef<HTMLFormElement>(null)
  const submitTrigger = useRef<HTMLButtonElement>(null)
  function cancelChange() {
    setPendingQuery(undefined)
    form.current?.reset()
  }
  useEffect(() => {
    if (navigatingBack) {
      setPendingQuery(undefined)
      form.current?.reset()
    }
  }, [navigatingBack])
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    const query: StructureQuery = { q: String(data.get("q") ?? ""), page: 1, pageSize: 20 }
    const group = String(data.get("group") ?? "")
    if (group) query.groupId = Number(group)
    if (query.q === state.taskQuery.q && query.groupId === state.taskQuery.groupId) return
    if (state.selections.length > 0) {
      setPendingQuery(query)
      return
    }
    resource.applyTaskFilter(query, true)
  }
  return (
    <>
      <form
        ref={form}
        key={`${state.taskQuery.q}:${state.taskQuery.groupId}`}
        onSubmit={submit}
        className="flex flex-wrap items-end gap-3"
      >
        <label className="min-w-[180px] flex-1 text-sm font-medium">
          Tìm công việc
          <input className={control} name="q" defaultValue={state.taskQuery.q} disabled={locked} />
        </label>
        <label className="min-w-[180px] flex-1 text-sm font-medium">
          Nhóm công việc
          <select
            className={control}
            name="group"
            defaultValue={state.taskQuery.groupId ?? ""}
            disabled={locked || state.optionsLoading}
          >
            <option value="">Tất cả nhóm</option>
            {state.groups.map((group) => (
              <option key={group.task_group_id} value={group.task_group_id}>
                {group.group_name}
              </option>
            ))}
          </select>
        </label>
        <Button ref={submitTrigger} type="submit" variant="outline" disabled={locked}>
          Tìm kiếm
        </Button>
      </form>
      <Dialog
        open={pendingQuery !== undefined && !state.denied && !navigatingBack}
        onOpenChange={(open) => {
          if (!open) cancelChange()
        }}
        alert
        title="Đổi bộ lọc và bỏ nháp?"
        description="Đổi bộ lọc công việc sẽ bỏ toàn bộ lựa chọn người nhận và lý do chưa lưu. Chuyển trang không làm mất nháp."
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          submitTrigger.current?.focus()
        }}
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={cancelChange}>
            Giữ bộ lọc và nháp
          </Button>
          <Button
            disabled={locked}
            onClick={() => {
              if (pendingQuery && resource.applyTaskFilter(pendingQuery, true))
                setPendingQuery(undefined)
            }}
          >
            Đổi bộ lọc và bỏ nháp
          </Button>
        </div>
      </Dialog>
    </>
  )
}
function CandidateFilter({ resource, locked }: { resource: AssignmentResource; locked: boolean }) {
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [skillId, setSkillId] = useState("")
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!state.activeTaskId) return
    const data = new FormData(event.currentTarget)
    const query: CandidateQuery = { q: String(data.get("q") ?? ""), page: 1, pageSize: 20 }
    for (const [name, key] of [
      ["department", "departmentId"],
      ["position", "positionId"],
      ["skill", "skillId"],
    ] as const) {
      const value = String(data.get(name) ?? "")
      if (value) query[key] = Number(value)
    }
    const minLevel = String(data.get("level") ?? "")
    const minYears = String(data.get("years") ?? "")
    if (minLevel) query.minLevel = minLevel as SkillLevel
    if (minYears) query.minYears = minYears
    void resource.loadCandidates(state.activeTaskId, query)
  }
  return (
    <div className="mt-5 space-y-3 border-t border-border pt-4">
      <h4 className="font-semibold">Tra người nhận trong ngữ cảnh công việc</h4>
      {state.optionsMessage && (
        <p role="alert" className="text-sm">
          {state.optionsMessage}{" "}
          <Button variant="ghost" onClick={() => void resource.loadOptions()}>
            Tải lại bộ lọc
          </Button>
        </p>
      )}
      <form onSubmit={submit} className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        <label className="text-sm font-medium">
          Mã, tên hoặc vị trí
          <input className={control} name="q" disabled={locked} />
        </label>
        <label className="text-sm font-medium">
          Phòng ban
          <select className={control} name="department" disabled={locked || state.optionsLoading}>
            <option value="">Tất cả</option>
            {state.departments.map((row) => (
              <option key={row.id} value={row.id}>
                {row.name}
              </option>
            ))}
          </select>
        </label>
        <label className="text-sm font-medium">
          Vị trí
          <select className={control} name="position" disabled={locked || state.optionsLoading}>
            <option value="">Tất cả</option>
            {state.positions.map((row) => (
              <option key={row.id} value={row.id}>
                {row.name}
              </option>
            ))}
          </select>
        </label>
        <label className="text-sm font-medium">
          Kỹ năng
          <select
            className={control}
            name="skill"
            disabled={locked || state.optionsLoading}
            value={skillId}
            onChange={(event) => setSkillId(event.target.value)}
          >
            <option value="">Tất cả</option>
            {state.skills.map((row) => (
              <option key={row.id} value={row.id}>
                {row.name}
              </option>
            ))}
          </select>
        </label>
        <label className="text-sm font-medium">
          Mức tối thiểu
          <select className={control} name="level" disabled={locked || !skillId}>
            <option value="">Không giới hạn</option>
            {Object.entries(skillLevels).map(([key, label]) => (
              <option key={key} value={key}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <label className="text-sm font-medium">
          Số năm tối thiểu
          <input
            className={control}
            name="years"
            inputMode="decimal"
            disabled={locked || !skillId}
            placeholder="0–60, tối đa 1 chữ số lẻ"
          />
        </label>
        <div className="sm:col-span-2 xl:col-span-3">
          <Button type="submit" variant="outline" disabled={locked}>
            Lọc người nhận
          </Button>
        </div>
      </form>
    </div>
  )
}
function Load({ value }: { value: AssignmentLoad }) {
  return (
    <span>
      {value.open_task_count} việc đang mở · {value.estimate_hours} giờ ước lượng ·{" "}
      {value.open_project_count} dự án có việc
    </span>
  )
}
function CandidateCard({
  candidate,
  selected,
  locked,
  onChoose,
}: {
  candidate: AssignmentCandidate
  selected: boolean
  locked: boolean
  onChoose: () => void
}) {
  const person = candidate.person
  let button = "Chọn người này"
  if (selected) button = "Đang chọn"
  return (
    <article className="space-y-3 rounded-lg border border-border p-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h4 className="font-semibold">{person.fullname}</h4>
          <p className="mt-1 text-xs text-muted-foreground">
            {person.employee_code} · {person.position ?? "Chưa có vị trí"} ·{" "}
            {person.department ?? "Chưa có phòng ban"} · {person.job_level ?? "Chưa có cấp bậc"}
          </p>
        </div>
        <Button variant="outline" size="sm" disabled={locked || selected} onClick={onChoose}>
          {button}
        </Button>
      </div>
      <p className="text-xs text-muted-foreground">
        <Load value={candidate.load} />
      </p>
      <ul className="space-y-1 text-sm">
        {candidate.skills.map((row) => {
          let official = "Chưa có năng lực chính thức"
          if (row.official_level !== null) official = skillLevels[row.official_level]
          let years = "Chưa cung cấp số năm"
          if (row.years_experience !== null) years = `${row.years_experience} năm`
          let required = "tham khảo"
          if (row.is_mandatory) required = "bắt buộc"
          let match = "chưa đạt mức yêu cầu"
          if (row.meets_level) match = "đạt mức yêu cầu"
          return (
            <li key={row.skill_id}>
              {row.skill_name}: {official}, {years}; yêu cầu {skillLevels[row.required_level]} (
              {required}) · {match}.
            </li>
          )
        })}
      </ul>
      {candidate.requires_override && (
        <p className="text-sm">Cần lý do ngoại lệ do thiếu hoặc chưa đạt kỹ năng bắt buộc.</p>
      )}
    </article>
  )
}
function Preview({ resource }: { resource: AssignmentResource }) {
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const preview = state.preview
  if (!preview) return null
  return (
    <div className="space-y-3">
      <p className="text-xs text-muted-foreground">
        Tải được đọc lúc {new Date(preview.observed_at).toLocaleString("vi-VN")}; chưa giữ chỗ hoặc
        lưu phân công.
      </p>
      {preview.people.map((person) => {
        const selected = state.selections.find(
          (row) => row.candidate?.person.employee_id === person.employee_id,
        )?.candidate
        return (
          <div
            key={person.employee_id}
            className="space-y-2 rounded-md border border-border p-3 text-sm"
          >
            <h3 className="font-semibold">{selected?.person.fullname}</h3>
            <p>
              Hiện có: <Load value={person.current_load} />
            </p>
            <p>
              Nhận thêm: {person.added_task_count} công việc · {person.added_estimate_hours} giờ ước
              lượng
            </p>
            <p className="font-medium">
              Sau toàn bộ nháp: <Load value={person.projected_load} />
            </p>
          </div>
        )
      })}
    </div>
  )
}
