BEGIN;

ALTER TABLE bugtracker.member_ship
    DROP CONSTRAINT member_ship_project_id_fkey,
    ADD CONSTRAINT member_ship_project_id_fkey
        FOREIGN KEY (project_id) REFERENCES bugtracker.project(id) ON DELETE NO ACTION;

ALTER TABLE bugtracker.invitation
    DROP CONSTRAINT invitation_project_id_fkey,
    ADD CONSTRAINT invitation_project_id_fkey
        FOREIGN KEY (project_id) REFERENCES bugtracker.project(id) ON DELETE NO ACTION;

ALTER TABLE bugtracker.join_request
    DROP CONSTRAINT join_request_project_id_fkey,
    ADD CONSTRAINT join_request_project_id_fkey
        FOREIGN KEY (project_id) REFERENCES bugtracker.project(id) ON DELETE NO ACTION;

ALTER TABLE bugtracker.ticket
    DROP CONSTRAINT ticket_project_id_fkey,
    ADD CONSTRAINT ticket_project_id_fkey
        FOREIGN KEY (project_id) REFERENCES bugtracker.project(id) ON DELETE NO ACTION;

ALTER TABLE bugtracker.fix_result
    DROP CONSTRAINT fix_result_ticket_id_fkey,
    ADD CONSTRAINT fix_result_ticket_id_fkey
        FOREIGN KEY (ticket_id) REFERENCES bugtracker.ticket(id) ON DELETE NO ACTION;

ALTER TABLE bugtracker.feedback
    DROP CONSTRAINT feedback_fix_result_fkey,
    ADD CONSTRAINT feedback_fix_result_fkey
        FOREIGN KEY (fix_result) REFERENCES bugtracker.fix_result(id) ON DELETE NO ACTION;

ALTER TABLE bugtracker.fix_confirmation
    DROP CONSTRAINT fix_confirmation_fix_result_id_fkey,
    ADD CONSTRAINT fix_confirmation_fix_result_id_fkey
        FOREIGN KEY (fix_result_id) REFERENCES bugtracker.fix_result(id) ON DELETE NO ACTION;

ALTER TABLE bugtracker.attachment
    DROP CONSTRAINT attachment_ticket_id_fkey,
    ADD CONSTRAINT attachment_ticket_id_fkey
        FOREIGN KEY (ticket_id) REFERENCES bugtracker.ticket(id) ON DELETE NO ACTION,
    DROP CONSTRAINT attachment_feedback_id_fkey,
    ADD CONSTRAINT attachment_feedback_id_fkey
        FOREIGN KEY (feedback_id) REFERENCES bugtracker.feedback(id) ON DELETE NO ACTION;

COMMIT;