export const SECTION_DEFS: Record<string, { label: string; collection: string }> = {
	experience: { label: 'Experience', collection: 'experience' },
	projects: { label: 'Projects', collection: 'projects' },
	education: { label: 'Education', collection: 'education' },
	certifications: { label: 'Certifications', collection: 'certifications' },
	awards: { label: 'Awards', collection: 'awards' },
	skills: { label: 'Skills', collection: 'skills' },
	posts: { label: 'Posts', collection: 'posts' },
	talks: { label: 'Talks', collection: 'talks' },
	testimonials: { label: 'Testimonials', collection: 'testimonials' },
	contacts: { label: 'Contact Methods', collection: 'contact_methods' }
};

export const DEFAULT_SECTION_ORDER = Object.keys(SECTION_DEFS);

export function getItemLabel(sectionKey: string, item: Record<string, unknown>): string {
	switch (sectionKey) {
		case 'experience':
			return `${item.title} at ${item.company}`;
		case 'projects':
			return item.title as string;
		case 'education':
			return `${item.degree || 'Degree'} - ${item.institution}`;
		case 'certifications':
			return `${item.name} (${item.issuer || 'Unknown issuer'})`;
		case 'awards':
			return `${item.title}${item.issuer ? ` (${item.issuer})` : ''}`;
		case 'skills':
			return `${item.name}${item.category ? ` (${item.category})` : ''}`;
		case 'posts':
			return item.title as string;
		case 'talks':
			return `${item.title}${item.event ? ` @ ${item.event}` : ''}`;
		case 'contacts':
			return `${item.label || item.type} - ${item.value}`;
		case 'testimonials':
			return `${item.author_name}${item.author_company ? ` - ${item.author_company}` : ''}`;
		default:
			return (item.title as string) || (item.name as string) || (item.id as string);
	}
}
