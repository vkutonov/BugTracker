CREATE UNIQUE INDEX join_request_one_pending_per_user_project
    ON bugtracker.join_request (user_id, project_id)
    WHERE status = 'Pending';