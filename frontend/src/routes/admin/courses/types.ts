export type Course = {
	id: string;
	title: string;
	slug: string;
	description: string;
	cover_image?: string;
	cover_image_library_url?: string;
	instructor_name: string;
	instructor_bio: string;
	access_tier: 'free' | 'paid';
	price: number;
	difficulty: 'beginner' | 'intermediate' | 'advanced';
	estimated_hours: number;
	tags: string[];
	learning_outcomes: string[];
	visibility: 'public' | 'unlisted' | 'private';
	is_draft: boolean;
	sequential_access: boolean;
	enable_progress: boolean;
	show_progress_bar: boolean;
	require_enrollment: boolean;
	enable_certificates: boolean;
	sort_order: number;
};

export type Module = {
	id: string;
	course: string;
	title: string;
	description: string;
	sort_order: number;
	drip_days_after_enrollment?: number;
	drip_unlock_date?: string;
};

export type Lesson = {
	id: string;
	module: string;
	title: string;
	content_type: 'video' | 'text' | 'mixed' | 'quiz';
	video_url: string;
	content: string;
	estimated_minutes: number;
	is_preview: boolean;
	sort_order: number;
	attachments?: string[];
};

export interface QuizQuestion {
	id?: string;
	question_text: string;
	question_type: 'multiple_choice' | 'true_false';
	options: { text: string; is_correct: boolean }[];
	explanation: string;
	points: number;
	sort_order: number;
}

export type Student = {
	email: string;
	progress_percent: number;
	lessons_completed: number;
	total_lessons: number;
	started_at: string;
	completed_at: string;
	last_accessed: string;
	has_certificate: boolean;
};

export type EnrollmentStats = {
	total_enrolled: number;
	completed: number;
	average_progress: number;
	completion_rate: number;
};
