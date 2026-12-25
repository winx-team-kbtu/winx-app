import { Component, Input, OnChanges } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { firstValueFrom } from 'rxjs';
import { AcademicService, OpenTeam, academicError } from '../../core/services/academic.service';
import { IconComponent } from '../../shared/icon/icon.component';
import { SheetComponent } from '../../shared/sheet/sheet.component';

const PAGE_SIZE = 20;

@Component({
  selector: 'app-team-catalogue',
  standalone: true,
  imports: [CommonModule, FormsModule, IconComponent, SheetComponent],
  templateUrl: './team-catalogue.component.html',
  styleUrls: ['./team.css', './recruitment.css'],
})
export class TeamCatalogueComponent implements OnChanges {
  @Input({ required: true }) courseId = 0;
  @Input() hasTeam = false;
  teams: OpenTeam[] = [];
  selected: OpenTeam | null = null;
  message = '';
  loading = false;
  hasMore = false;
  busy = false;
  error = '';
  private requestId = 0;
  constructor(private api: AcademicService) {}
  ngOnChanges(): void {
    this.selected = null;
    void this.load();
  }
  async load(more = false): Promise<void> {
    const request = ++this.requestId;
    if (!more) this.teams = [];
    this.loading = true;
    this.error = '';
    try {
      const result = await firstValueFrom(this.api.openTeams(this.courseId, this.teams.length));
      if (request !== this.requestId) return;
      const page = result.data ?? [];
      const known = new Set(this.teams.map((team) => team.id));
      this.teams = [...this.teams, ...page.filter((team) => !known.has(team.id))];
      this.hasMore = page.length === PAGE_SIZE;
    } catch (err) {
      if (request === this.requestId) this.error = academicError(err);
    } finally {
      if (request === this.requestId) this.loading = false;
    }
  }
  choose(team: OpenTeam): void {
    this.message = '';
    this.error = '';
    this.selected = team;
  }
  close(): void {
    if (this.busy) return;
    this.selected = null;
    this.error = '';
  }
  async apply(): Promise<void> {
    const team = this.selected;
    if (!team || this.busy) return;
    this.busy = true;
    this.error = '';
    try {
      await firstValueFrom(this.api.applyToTeam(team.id, this.message.trim()));
      team.request_status = 'pending';
      this.selected = null;
    } catch (err) {
      this.error = academicError(err);
    } finally {
      this.busy = false;
    }
  }
  async cancel(team: OpenTeam): Promise<void> {
    if (this.busy) return;
    this.busy = true;
    this.error = '';
    try {
      await firstValueFrom(this.api.cancelApplication(team.id));
      // The creator may have answered meanwhile, so the server state is read again.
      await this.load();
    } catch (err) {
      this.error = academicError(err);
    } finally {
      this.busy = false;
    }
  }
}
