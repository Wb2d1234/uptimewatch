import { formatDuration } from './format';

describe('formatDuration', () => {
  it('formats seconds', () => expect(formatDuration(45)).toBe('45 с'));
  it('formats minutes', () => expect(formatDuration(125)).toBe('2 мин 5 с'));
  it('formats hours', () => expect(formatDuration(3700)).toBe('1 ч 1 мин'));
  it('formats days', () => expect(formatDuration(90000)).toBe('1 д 1 ч'));
});