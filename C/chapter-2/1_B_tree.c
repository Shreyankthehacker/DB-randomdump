#include<stdint.h>

typedef struct BNode BNode; // forward declaration of BNOde 

typedef BNode *(*GetFunc)(uint64_t page_num);
typedef uint64_t (*NewFunc)(BNode *node);
typedef void (*DelFunc)(uint64_t page_num);

