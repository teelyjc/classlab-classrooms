CREATE TABLE IF NOT EXISTS public.users (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  email VARCHAR(255),
  username VARCHAR(255),
  password VARCHAR(255),
  firstname VARCHAR(255),
  lastname VARCHAR(255),
  profile_picture_url TEXT,
  created_at TIMESTAMP,
  updated_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS public.sessions (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  user_id VARCHAR(40) NOT NULL,
  ip_address TEXT,
  user_agent TEXT,
  created_at TIMESTAMP,
  expired_at TIMESTAMP,
  CONSTRAINT user_sessions FOREIGN KEY (user_id) REFERENCES public.users(id)
);

CREATE TABLE IF NOT EXISTS public.classrooms (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  owner_id VARCHAR(40) NOT NULL,
  title VARCHAR(255),
  description VARCHAR(255),
  created_at TIMESTAMP,
  updated_at TIMESTAMP,
  CONSTRAINT owner FOREIGN KEY (owner_id) REFERENCES public.users(id)
);

CREATE TABLE IF NOT EXISTS public.participants (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  user_id VARCHAR(40) NOT NULL,
  classroom_id VARCHAR(40) NOT NULL,
  created_at TIMESTAMP,
  updated_at TIMESTAMP,

  CONSTRAINT user_participants FOREIGN KEY(user_id) REFERENCES public.users(id),
  CONSTRAINT classroom_participants FOREIGN KEY(classroom_id) REFERENCES public.classrooms(id)
);

CREATE TYPE assignment_status AS ENUM('Draft', 'Created');

CREATE TABLE IF NOT EXISTS public.assignments (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  classroom_id VARCHAR(40) NOT NULL,
  title VARCHAR(255),
  description VARCHAR(255),
  status assignment_status,
  created_at TIMESTAMP,
  updated_at TIMESTAMP,
  expired_at TIMESTAMP,

  CONSTRAINT classroom_assignments FOREIGN KEY(classroom_id) REFERENCES public.classrooms(id)
);

CREATE TABLE IF NOT EXISTS public.lessons (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  assignment_id VARCHAR(40) NOT NULL,
  created_at TIMESTAMP,
  updated_at TIMESTAMP,
  CONSTRAINT lesson_assignments FOREIGN KEY(assignment_id) REFERENCES public.assignments(id)
);

CREATE TABLE IF NOT EXISTS public.invitations (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  classroom_id VARCHAR(255),
  code VARCHAR(10),
  used_count INT,
  created_at TIMESTAMP,
  expired_at TIMESTAMP,

  CONSTRAINT invitation_classroom FOREIGN KEY(classroom_id) REFERENCES public.classrooms(id)
);


CREATE TABLE IF NOT EXISTS public.submissions (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  user_id VARCHAR(40) NOT NULL,
  assignment_id VARCHAR(40) NOT NULL,
  created_at TIMESTAMP,
  updated_at TIMESTAMP,

  CONSTRAINT submission_users FOREIGN KEY(user_id) REFERENCES public.users(id),
  CONSTRAINT submission_assignments FOREIGN KEY(assignment_id) REFERENCES public.assignments(id)
);
