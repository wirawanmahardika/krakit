declare module "bun:test" {
  export function describe(label: string, fn: () => void): void;
  export function it(label: string, fn: () => void | Promise<void>): void;
  export function test(label: string, fn: () => void | Promise<void>): void;

  interface Matchers<T> {
    toBe(expected: T): void;
    toEqual(expected: unknown): void;
    not: Matchers<T>;
  }

  export function expect<T>(actual: T): Matchers<T>;
}
