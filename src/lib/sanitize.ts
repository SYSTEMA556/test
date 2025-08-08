import sanitize, { IOptions } from 'sanitize-html';

export const sanitizeOptions: IOptions = {
  allowedTags: [
    'p','br','hr','a','strong','em','ul','ol','li','blockquote',
    'code','pre','h1','h2','h3','img'
  ],
  allowedAttributes: {
    a: ['href','name','target','rel'],
    img: ['src','alt','title','width','height'],
    '*': ['title']
  },
  allowedSchemes: ['http','https'],
  allowedSchemesByTag: { img: ['http','https'] },
  allowProtocolRelative: false,
  allowedStyles: {},                 // インラインCSS禁止
  disallowedTagsMode: 'discard',
  selfClosing: ['img','br','hr'],
  enforceHtmlBoundary: true,
  transformTags: {
    a: (_tag, attr) => ({
      tagName: 'a',
      attribs: {
        href: attr.href || '#',
        target: '_blank',
        rel: 'noopener noreferrer nofollow ugc'
      }
    }),
    img: (_tag, attr) => ({
      tagName: 'img',
      attribs: { src: attr.src || '', alt: attr.alt || '' }
    })
  },
  exclusiveFilter: (frame) => {
    // 空の要素を落とす
    return !frame.text.trim() && (!frame.tag || frame.tag === 'p');
  }
};

export function safeSanitize(html: string) {
  return sanitize(html, sanitizeOptions);
}
