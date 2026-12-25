import { Component, Input, OnChanges, SimpleChanges } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { firstValueFrom } from 'rxjs';
import {
  AcademicService,
  Candidate,
  TaskInput,
  TaskStatus,
  TeamTask,
  academicError,
} from '../../core/services/academic.service';
import { IconComponent } from '../../shared/icon/icon.component';
import { SheetComponent } from '../../shared/sheet/sheet.component';
import { isOverdue, tasksByStatus } from './team-tasks';

@Component({
  selector: 'app-team-board',
  standalone: true,
  imports: [CommonModule, FormsModule, IconComponent, SheetComponent],
  templateUrl: './team-board.component.html',
  styleUrls: ['./team-board.component.css'],
})
export class TeamBoardComponent implements OnChanges {
  @Input({ required: true }) courseId = 0;
  @Input() members: Candidate[] = [];
  @Input() myId = 0;
  readonly statuses: { id: TaskStatus; label: string }[] = [
    { id: 'todo', label: 'Сделать' },
    { id: 'doing', label: 'В работе' },
    { id: 'done', label: 'Готово' },
  ];
  tasks: TeamTask[] = [];
  form: TaskInput | null = null;
  editedId = 0;
  loading = false;
  loadFailed = false;
  busy = false;
  error = '';
  isOverdue = isOverdue;
  private requestId = 0;
  constructor(private api: AcademicService) {}
  ngOnChanges(changes: SimpleChanges): void {
    if (changes['courseId']) void this.load();
  }
  inStatus(status: TaskStatus): TeamTask[] {
    return tasksByStatus(this.tasks, status);
  }
  trackTask(_index: number, task: TeamTask): number {
    return task.id;
  }
  assignee(id: number | null): string {
    if (!id) return 'Без исполнителя';
    const name = this.members.find((member) => member.user_id === id)?.name || 'Студент';
    return id === this.myId ? `${name} (вы)` : name;
  }
  async load(): Promise<void> {
    const request = ++this.requestId;
    this.tasks = [];
    this.loading = true;
    this.loadFailed = false;
    this.error = '';
    try {
      const result = await firstValueFrom(this.api.tasks(this.courseId));
      if (request === this.requestId) this.tasks = result.data ?? [];
    } catch (err) {
      if (request !== this.requestId) return;
      this.loadFailed = true;
      this.error = academicError(err);
    } finally {
      if (request === this.requestId) this.loading = false;
    }
  }
  add(): void {
    this.open(0, { title: '', status: 'todo', assignee_id: null, due_date: null });
  }
  edit(task: TeamTask): void {
    this.open(task.id, {
      title: task.title,
      status: task.status,
      assignee_id: task.assignee_id,
      due_date: task.due_date,
    });
  }
  close(): void {
    if (this.busy) return;
    this.form = null;
    this.error = '';
  }
  async save(): Promise<void> {
    const form = this.form;
    if (!form?.title.trim()) return;
    const input = { ...form, title: form.title.trim(), due_date: form.due_date || null };
    await this.run(async () => {
      const result = await firstValueFrom(
        this.editedId
          ? this.api.updateTask(this.courseId, this.editedId, input)
          : this.api.createTask(this.courseId, input),
      );
      this.put(result.data);
      this.form = null;
    });
  }
  async move(task: TeamTask, status: TaskStatus): Promise<void> {
    await this.run(async () => {
      const { title, assignee_id, due_date } = task;
      const result = await firstValueFrom(
        this.api.updateTask(this.courseId, task.id, { title, assignee_id, due_date, status }),
      );
      this.put(result.data);
    });
  }
  async remove(): Promise<void> {
    const id = this.editedId;
    if (!id) return;
    await this.run(async () => {
      await firstValueFrom(this.api.deleteTask(this.courseId, id));
      this.tasks = this.tasks.filter((task) => task.id !== id);
      this.form = null;
    });
  }
  private open(id: number, form: TaskInput): void {
    this.error = '';
    this.editedId = id;
    this.form = form;
  }
  private put(task: TeamTask): void {
    this.tasks = [...this.tasks.filter((item) => item.id !== task.id), task];
  }
  private async run(action: () => Promise<void>): Promise<void> {
    if (this.busy) return;
    this.busy = true;
    this.error = '';
    try {
      await action();
    } catch (err) {
      this.error = academicError(err);
    } finally {
      this.busy = false;
    }
  }
}
