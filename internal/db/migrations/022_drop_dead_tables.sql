-- These tables had no Go references (PRD §20.5). Drop them instead of leaving
-- orphaned schema that pretends a feature exists.
DROP TABLE IF EXISTS ai_grading_drafts;
DROP TABLE IF EXISTS ai_lesson_summaries;
DROP TABLE IF EXISTS syllabi_documents;
DROP TABLE IF EXISTS question_difficulty_indices;
DROP TABLE IF EXISTS attitude_point_ledgers;
DROP TABLE IF EXISTS peer_report_clusters;
