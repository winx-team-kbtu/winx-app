import { Component } from '@angular/core';
import { Router, RouterOutlet } from '@angular/router';
import { NavbarComponent } from './shared/navbar/navbar.component';
import { AuthService } from './core/services/auth.service';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet, NavbarComponent, CommonModule],
  template: `
    <app-navbar *ngIf="showNavbar"></app-navbar>
    <router-outlet></router-outlet>
  `,
  styles: [
    `
      :host {
        display: block;
        min-height: 100vh;
      }
    `,
  ],
})
export class AppComponent {
  constructor(
    private auth: AuthService,
    private router: Router,
  ) {}

  get showNavbar(): boolean {
    const path = this.router.routerState.snapshot.root.firstChild?.routeConfig?.path;
    return (
      this.auth.isLoggedIn() && !!path && !['login', 'register', 'onboarding', 'admin'].includes(path)
    );
  }
}
