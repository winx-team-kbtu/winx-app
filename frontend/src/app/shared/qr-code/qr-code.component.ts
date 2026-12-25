import { Component, Input, OnChanges } from '@angular/core';
import { CommonModule } from '@angular/common';

// Light border required by the QR specification, in modules.
const QUIET_ZONE = 4;

@Component({
  selector: 'app-qr-code',
  standalone: true,
  imports: [CommonModule],
  template: `<svg
    *ngIf="path"
    role="img"
    shape-rendering="crispEdges"
    [attr.aria-label]="label"
    [attr.viewBox]="viewBox"
  >
    <rect width="100%" height="100%" fill="#fff" />
    <path [attr.d]="path" fill="#16140f" />
  </svg>`,
  styles: [
    `
      :host {
        display: block;
        min-height: 220px;
        margin-top: 18px;
        text-align: center;
      }
      svg {
        width: 220px;
        height: 220px;
        border: 1px solid var(--line);
        border-radius: 12px;
      }
    `,
  ],
})
export class QrCodeComponent implements OnChanges {
  @Input({ required: true }) value = '';
  @Input() label = 'QR-код';
  path = '';
  viewBox = '';
  async ngOnChanges(): Promise<void> {
    const value = this.value;
    this.path = '';
    try {
      // Loaded on demand to keep the encoder out of the initial bundle.
      const qr = await import('qrcode');
      const { create } = qr.default ?? qr;
      const { size, data } = create(value, { errorCorrectionLevel: 'M' }).modules;
      if (value !== this.value) return;
      let path = '';
      for (let i = 0; i < data.length; i++) {
        if (data[i])
          path += `M${(i % size) + QUIET_ZONE} ${Math.floor(i / size) + QUIET_ZONE}h1v1h-1z`;
      }
      const side = size + QUIET_ZONE * 2;
      this.viewBox = `0 0 ${side} ${side}`;
      this.path = path;
    } catch {
      // The text code next to the image remains usable.
    }
  }
}
