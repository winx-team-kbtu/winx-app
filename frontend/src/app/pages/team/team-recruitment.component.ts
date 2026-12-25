import { Component, EventEmitter, Input, OnChanges, Output } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { firstValueFrom } from 'rxjs';
import {
  AcademicService,
  JoinRequest,
  Recruitment,
  academicError,
} from '../../core/services/academic.service';
import { SheetComponent } from '../../shared/sheet/sheet.component';

@Component({
  selector: 'app-team-recruitment',
  standalone: true,
  imports: [CommonModule, FormsModule, SheetComponent],
  templateUrl: './team-recruitment.component.html',
  styleUrls: ['./team.css', './recruitment.css'],
})
export class TeamRecruitmentComponent implements OnChanges {
  @Input({ required: true }) courseId = 0;
  @Input() full = false;
  @Output() joined = new EventEmitter<void>();
  recruitment: Recruitment | null = null;
  editing = false;
  description = '';
  roles = '';
  isOpen = false;
  busy = false;
  error = '';
  private requestId = 0;
  constructor(private api: AcademicService) {}
  ngOnChanges(): void {
    void this.load();
  }
  async load(): Promise<void> {
    const request = ++this.requestId;
    this.error = '';
    try {
      const result = await firstValueFrom(this.api.recruitment(this.courseId));
      if (request === this.requestId) this.recruitment = result.data;
    } catch (err) {
      if (request === this.requestId) this.error = academicError(err);
    }
  }
  edit(): void {
    if (!this.recruitment) return;
    this.description = this.recruitment.description;
    this.roles = this.recruitment.looking_for.join(', ');
    // Opening the form from a closed state means the creator wants to start recruiting.
    this.isOpen = true;
    this.error = '';
    this.editing = true;
  }
  close(): void {
    if (this.busy) return;
    this.editing = false;
    this.error = '';
  }
  async save(): Promise<void> {
    if (this.busy) return;
    this.busy = true;
    this.error = '';
    try {
      const result = await firstValueFrom(
        this.api.saveRecruitment(this.courseId, {
          description: this.description.trim(),
          looking_for: this.roles
            .split(',')
            .map((role) => role.trim())
            .filter(Boolean),
          is_open: this.isOpen,
        }),
      );
      this.recruitment = result.data;
      this.editing = false;
    } catch (err) {
      this.error = academicError(err);
    } finally {
      this.busy = false;
    }
  }
  async decide(request: JoinRequest, decision: 'accept' | 'decline'): Promise<void> {
    if (this.busy) return;
    this.busy = true;
    this.error = '';
    try {
      await firstValueFrom(this.api.decideApplication(request.id, decision));
      if (decision === 'accept') this.joined.emit();
      else await this.load();
    } catch (err) {
      const message = academicError(err);
      // The request may have been withdrawn, so the list is refreshed as well.
      await this.load();
      this.error = message;
    } finally {
      this.busy = false;
    }
  }
}
