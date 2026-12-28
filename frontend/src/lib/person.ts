import type * as f3 from 'family-chart';

/** "Born 1970" for living people, "1916 – 1989" for people who have died. */
export function lifeDates(person: f3.Datum): string {
	const { birthday, death } = person.data;
	if (death) return `${birthday || '?'} – ${death}`;
	return birthday ? `Born ${birthday}` : '';
}
