import type * as f3 from 'family-chart';

/** "2004-01-07" → "Jan 7, 2004". Partial dates ("1902", "1902-03") are shown as written. */
export const formatDate = (d: string) =>
	d.length === 10
		? new Date(d).toLocaleDateString('en-US', { dateStyle: 'medium', timeZone: 'UTC' })
		: d;

/** "/data/a/b.png" → "/thumbs/a/b.jpg", the thumbnail the backend makes (backend/thumbs.go). */
export const thumbURL = (src: string) => src.replace(/^\/data\/(.*)\.\w+$/, '/thumbs/$1.jpg');

/** "Born 1970" for living people, "1916 – 1989" for people who have died.
 *  Full dates are written out ("Jan 7, 2004"); yearsOnly cuts them down to the year. */
export function lifeDates(person: f3.Datum, yearsOnly = false): string {
	let { birthday, death } = person.data as { birthday?: string; death?: string };
	const format = yearsOnly ? (d: string) => d.slice(0, 4) : formatDate;
	birthday = birthday && format(birthday);
	death = death && format(death);
	if (death) return `${birthday || '?'} – ${death}`;
	return birthday ? `Born ${birthday}` : '';
}
