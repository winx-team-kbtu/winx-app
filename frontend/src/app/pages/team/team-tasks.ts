import type { TaskStatus, TeamTask } from '../../core/services/academic.service';

// Dates are compared as YYYY-MM-DD strings in the user's own calendar.
export function localDate(now: Date): string {
  const pad = (value: number) => String(value).padStart(2, '0');
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function isOverdue(
  task: Pick<TeamTask, 'due_date' | 'status'>,
  today = localDate(new Date()),
): boolean {
  return task.status !== 'done' && !!task.due_date && task.due_date < today;
}

// Nearest deadline first, tasks without a deadline last.
export function tasksByStatus(tasks: TeamTask[], status: TaskStatus): TeamTask[] {
  return tasks
    .filter((task) => task.status === status)
    .sort((a, b) => {
      const first = a.due_date ?? '9999-12-31';
      const second = b.due_date ?? '9999-12-31';
      return first === second ? a.id - b.id : first < second ? -1 : 1;
    });
}
