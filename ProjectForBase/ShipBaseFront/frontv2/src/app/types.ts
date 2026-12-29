export type Role = 'client' | 'admin';

export type Session = {
  token: string;
  state_number: string;
  owner_full_name: string;
  role?: Role;
};

export type RawSession = Partial<Session> & {
  stateNumber?: string;
  ownerFullName?: string;
};

export type QueueItem = {
  id: number;
  state_number: string;
  trailer_number: string;
  return_time: string;
  return_date: string;
  swimming_area: string;
  status: string;
  created_at: string;
};

export type LaunchForm = {
  state_number: string;
  trailer_number: string;
  return_date: string;
  return_time: string;
  swimming_area: string;
};

export type StatusResponse = {
  position: number;
  status: string;
  notification: string;
};
