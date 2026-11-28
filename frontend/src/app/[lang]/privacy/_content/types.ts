export type PrivacyContent = {
  title: string;
  description: string;
  lastUpdated: string;
  draft: string;
  back: string;
  sections: { title: string; body: React.ReactNode }[];
};
