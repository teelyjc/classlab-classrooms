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

INSERT INTO public.users (id, email, username, firstname, lastname, profile_picture_url, created_at, updated_at)
VALUES ('0', 'teelyjc@gmail.com', 'teelyjc', 'Tannatee', 'Juchan', '/', NOW(), NOW());

CREATE TABLE IF NOT EXISTS public.sessions (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  user_id VARCHAR(40) NOT NULL,
  ip_address TEXT,
  user_agent TEXT,
  created_at TIMESTAMP,
  expired_at TIMESTAMP,
  CONSTRAINT user_sessions FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS public.classrooms (
  id BIGINT NOT NULL PRIMARY KEY,
  title VARCHAR(255),
  description VARCHAR(255),
  created_at TIMESTAMP,
  updated_at TIMESTAMP
);

CREATE TYPE participant_role AS ENUM(
  'Owner',
  'Co-Owner',
  'Member'
);

CREATE TABLE IF NOT EXISTS public.participants (
  id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id VARCHAR(40) NOT NULL,
  classroom_id BIGINT NOT NULL,
  joined_at TIMESTAMP,
  role participant_role,
  CONSTRAINT user_participants FOREIGN KEY(user_id) REFERENCES public.users(id) ON DELETE CASCADE,
  CONSTRAINT classroom_participants FOREIGN KEY(classroom_id) REFERENCES public.classrooms(id) ON DELETE CASCADE
);

CREATE TYPE assignment_status AS ENUM(
  'Draft',
  'Created'
);

CREATE TABLE IF NOT EXISTS public.assignments (
  id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  classroom_id BIGINT,
  title VARCHAR(255),
  description VARCHAR(255),
  status assignment_status,
  created_at TIMESTAMP,
  updated_at TIMESTAMP,
  expired_at TIMESTAMP,

  CONSTRAINT classroom_assignments PRIMARY KEY(classroom_id) REFERENCES public.classrooms(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS public.lessons (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  classroom_id BIGINT NOT NULL,
  source_url TEXT,
  created_at TIMESTAMP,
  updated_at TIMESTAMP,
  CONSTRAINT lessons_classroom FOREIGN KEY(classroom_id) REFERENCES public.classrooms(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS public.invitations (
  id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  classroom_id BIGINT NOT NULL,
  code VARCHAR(10),
  created_at TIMESTAMP,
  expired_at TIMESTAMP,

  CONSTRAINT invitation_classroom FOREIGN KEY(classroom_id) REFERENCES public.classrooms(id) ON DELETE CASCADE
);


CREATE TABLE IF NOT EXISTS public.submissions (
  id VARCHAR(40) NOT NULL PRIMARY KEY,
  user_id VARCHAR(40) NOT NULL,
  assignment_id INT NOT NULL,
  created_at TIMESTAMP,
  updated_at TIMESTAMP,

  CONSTRAINT submission_users FOREIGN KEY(user_id) REFERENCES public.users(id) ON DELETE CASCADE,
  CONSTRAINT submission_assignments FOREIGN KEY(assignment_id) REFERENCES public.assignments(id) ON DELETE CASCADE
);
