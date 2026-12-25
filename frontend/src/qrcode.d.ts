// Only the part of the qrcode package that the app uses. The published typings
// depend on @types/node, which does not compile with the TypeScript version of Angular 17.
declare module 'qrcode' {
  export function create(
    text: string,
    options?: { errorCorrectionLevel?: 'L' | 'M' | 'Q' | 'H' },
  ): { modules: { size: number; data: Uint8Array } };
}
