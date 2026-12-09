import type { ProjectSummary } from "./project-api"

export function ServerProjectProgress({ progress }: { progress: ProjectSummary["progress"] }) {
  if (progress.percent === null)
    return <span className="text-sm text-muted-foreground">Chưa có dữ liệu</span>
  return (
    <div className="project-progress">
      <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
        <span className="font-medium tabular-nums">{progress.percent}%</span>
        <span className="text-xs text-muted-foreground">
          {progress.done_or_closed}/{progress.total_effective} công việc
        </span>
      </div>
      <div className="project-progress-track" aria-hidden="true">
        <span style={{ width: `${progress.percent}%` }} />
      </div>
    </div>
  )
}
