type LivePreviewProps = {
  content: string;
};

export const LivePreview = ({ content }: LivePreviewProps) => {
  return <textarea>{content}</textarea>;
};
