export default {
    fetch: (req) => new Response(req.headers.get('cf-connecting-ip')),
};
